package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"sigs.k8s.io/yaml"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"chantico/api/v1alpha1"
	"chantico/internal/webapp/internal/graph"
	"chantico/internal/webapp/internal/html"
	"chantico/internal/webapp/internal/kubernetes"
)

type HTTPServer struct {
	server *http.Server
	port   int
}

type HTTPServerHandler struct {
	Renderer   *html.TemplateRenderer
	Kubernetes *kubernetes.KubernetesClient
	ReadOnly   bool
}

type HTTPServerConfig struct {
	Port              int
	ReadHeaderTimeout time.Duration
}

func New(h *HTTPServerHandler, config *HTTPServerConfig) *HTTPServer {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(html.StaticFS()))))
	mux.HandleFunc("GET /{$}", h.HomePage)
	mux.HandleFunc("GET /mib-files", h.MIBFilesPage)

	mux.HandleFunc("GET /api/graph", h.GraphAPI)
	mux.HandleFunc("GET /api/namespaces", h.NamespacesAPI)

	mux.HandleFunc("GET /api/nodes/suggest", h.SuggestAPI)
	mux.HandleFunc("GET /api/nodes/new", h.writable(h.NewNodeAPI))
	mux.HandleFunc("POST /api/nodes", h.writable(h.CreateNodeAPI))

	mux.HandleFunc("GET /api/nodes/{id}", h.NodeAPI)
	mux.HandleFunc("PUT /api/nodes/{id}", h.writable(h.UpdateNodeAPI))
	mux.HandleFunc("DELETE /api/nodes/{id}", h.writable(h.DeleteNodeAPI))

	server := &http.Server{
		Addr:              ":" + strconv.Itoa(config.Port),
		Handler:           mux,
		ReadHeaderTimeout: config.ReadHeaderTimeout,
	}

	return &HTTPServer{
		server: server,
		port:   config.Port,
	}
}

func (s HTTPServer) Run(errChannel chan<- error) {
	fmt.Println("Starting HTTP server on port:", s.port)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("Error in HTTP server")
		errChannel <- err
	}
}

func (s HTTPServer) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (h *HTTPServerHandler) GraphAPI(w http.ResponseWriter, r *http.Request) {
	namespace := r.URL.Query().Get("namespace")
	nodes, err := h.Kubernetes.GetDataCenterResources(namespace)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if name := r.URL.Query().Get("node"); name != "" {
		nodes = graph.Neighbourhood(nodes, namespace+"-"+name)
		if nodes == nil {
			http.Error(w, "node not found", http.StatusNotFound)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(graph.BuildElements(nodes))
}

func (h *HTTPServerHandler) NamespacesAPI(w http.ResponseWriter, r *http.Request) {
	namespaces, err := h.Kubernetes.ListDataCenterNamespaces()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Renderer.RenderNamespacesPartial(w, html.NamespacesPartialData{
		Namespaces: html.NewNamespaceOptions(namespaces, r.URL.Query().Get("namespace")),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HTTPServerHandler) NewNodeAPI(w http.ResponseWriter, r *http.Request) {
	namespace := r.URL.Query().Get("namespace")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Renderer.RenderNewNodePartial(w, html.NewNodePartialData{Namespace: namespace}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HTTPServerHandler) CreateNodeAPI(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dcr, err := h.Kubernetes.CreateDataCenterResource([]byte(r.PostFormValue("manifest")))
	if errors.Is(err, kubernetes.ErrInvalidManifest) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errors.Is(err, kubernetes.ErrAlreadyExists) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Trigger", `{"node-selected": {"id": "`+dcr.GetNamespace()+"-"+dcr.GetName()+`"}}`)
	h.renderNode(w, dcr.GetNamespace()+"-"+dcr.GetName(), dcr, false)
}

func (h *HTTPServerHandler) writable(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.ReadOnly {
			http.Error(w, "webapp is in read-only mode", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (h *HTTPServerHandler) NodeAPI(w http.ResponseWriter, r *http.Request) {
	editing := !h.ReadOnly && r.URL.Query().Get("edit") == "true"
	h.writeNode(w, r.PathValue("id"), editing)
}

func (h *HTTPServerHandler) writeNode(w http.ResponseWriter, id string, editing bool) {
	dcr, err := h.Kubernetes.GetDataCenterResource(id)
	if errors.Is(err, kubernetes.ErrNotFound) {
		http.Error(w, "node not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.renderNode(w, id, dcr, editing)
}

const suggestionLimit = 10

func (h *HTTPServerHandler) SuggestAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if query == "" {
		return
	}

	nodes, err := h.Kubernetes.GetDataCenterResources(r.URL.Query().Get("namespace"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var items []html.SuggestionItem
	for _, node := range nodes {
		if strings.Contains(strings.ToLower(node.Label), query) {
			items = append(items, html.SuggestionItem{Label: node.Label})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Label < items[j].Label })
	if len(items) > suggestionLimit {
		items = items[:suggestionLimit]
	}

	if err := h.Renderer.RenderSuggestionsPartial(w, html.SuggestionsPartialData{Items: items}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HTTPServerHandler) UpdateNodeAPI(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	dcr, err := h.Kubernetes.UpdateDataCenterResource(id, []byte(r.PostFormValue("manifest")))
	if errors.Is(err, kubernetes.ErrNotFound) {
		http.Error(w, "node not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, kubernetes.ErrInvalidManifest) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.renderNode(w, id, dcr, false)
}

func (h *HTTPServerHandler) DeleteNodeAPI(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := h.Kubernetes.DeleteDataCenterResource(id)
	if errors.Is(err, kubernetes.ErrNotFound) {
		http.Error(w, "node not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Trigger", "node-deleted")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<h2>Selected node</h2><p>None</p>`))

}

func (h *HTTPServerHandler) renderNode(w http.ResponseWriter, id string, dcr *v1alpha1.DataCenterResource, editing bool) {
	editable := dcr.DeepCopy()
	editable.ManagedFields = nil
	editable.CreationTimestamp = metav1.Time{}
	editable.UID = ""
	editable.ResourceVersion = ""
	editable.Generation = 0
	editable.Finalizers = nil
	editable.Status = v1alpha1.DataCenterResourceStatus{}

	manifest, err := yaml.Marshal(editable)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	parents := dcr.Spec.ParentNames()
	data := html.NodePartialData{
		ID:           id,
		Name:         dcr.GetName(),
		Namespace:    dcr.GetNamespace(),
		Type:         dcr.Spec.Type,
		Parents:      parents,
		EnergyMetric: dcr.Spec.EnergyMetric,
		Status:       kubernetes.NodeStatus(dcr.Status.Conditions),
		Manifest:     string(manifest),
		Editing:      editing,
		ReadOnly:     h.ReadOnly,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Renderer.RenderNodePartial(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *HTTPServerHandler) MIBFilesPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.Renderer.RenderMIBFilesPage(w)
}

func (h *HTTPServerHandler) HomePage(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Handling home page request:", r.URL.Path)

	namespaces, err := h.Kubernetes.ListDataCenterNamespaces()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		h.Renderer.RenderErrorPage(w, html.ErrorPageData{
			Host:           h.Kubernetes.Host,
			CurrentContext: h.Kubernetes.CurrentContext,
			Error:          err.Error(),
		})
		return
	}

	h.Renderer.RenderHomePage(w, html.HomePageData{
		Host:           h.Kubernetes.Host,
		CurrentContext: h.Kubernetes.CurrentContext,
		Namespaces:     html.NewNamespaceOptions(namespaces, ""),
		ReadOnly:       h.ReadOnly,
	})
}
