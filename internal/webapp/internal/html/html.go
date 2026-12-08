package html

import (
	"embed"
	"html/template"
	"io"
	"io/fs"
)

//go:embed templates/*.html templates/partials/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

func StaticFS() fs.FS {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

type TemplateRenderer struct {
	tmpl *template.Template
}

func New() (*TemplateRenderer, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/*.html", "templates/partials/*.html")
	if err != nil {
		return nil, err
	}
	return &TemplateRenderer{
		tmpl: tmpl,
	}, nil
}

type HomePageData struct {
	Host           string
	CurrentContext string
	Namespaces     []NamespaceOption
	ReadOnly       bool
}

type NamespaceOption struct {
	Name     string
	Selected bool
}

func NewNamespaceOptions(names []string, selected string) []NamespaceOption {
	options := make([]NamespaceOption, 0, len(names))
	found := false
	for _, name := range names {
		isSelected := name == selected
		found = found || isSelected
		options = append(options, NamespaceOption{Name: name, Selected: isSelected})
	}
	if !found && len(options) > 0 {
		options[0].Selected = true
	}
	return options
}

type NamespacesPartialData struct {
	Namespaces []NamespaceOption
}

func (r *TemplateRenderer) RenderNamespacesPartial(w io.Writer, d NamespacesPartialData) error {
	return r.tmpl.ExecuteTemplate(w, "namespace-options.html", d)
}

func (r *TemplateRenderer) RenderHomePage(w io.Writer, d HomePageData) {
	_ = r.tmpl.ExecuteTemplate(w, "home.html", d)
}

type NodePartialData struct {
	ID           string
	Name         string
	Namespace    string
	Type         string
	Parents      []string
	EnergyMetric string
	Status       string
	Manifest     string
	Editing      bool
	ReadOnly     bool
}

func (r *TemplateRenderer) RenderNodePartial(w io.Writer, d NodePartialData) error {
	return r.tmpl.ExecuteTemplate(w, "node.html", d)
}

type NewNodePartialData struct {
	Namespace string
}

func (r *TemplateRenderer) RenderNewNodePartial(w io.Writer, d NewNodePartialData) error {
	return r.tmpl.ExecuteTemplate(w, "new-node.html", d)
}

type SuggestionItem struct {
	Label string
}

type SuggestionsPartialData struct {
	Items []SuggestionItem
}

func (r *TemplateRenderer) RenderSuggestionsPartial(w io.Writer, d SuggestionsPartialData) error {
	return r.tmpl.ExecuteTemplate(w, "suggestions.html", d)
}

func (r *TemplateRenderer) RenderMIBFilesPage(w io.Writer) {
	_ = r.tmpl.ExecuteTemplate(w, "mib-files.html", nil)
}

type ErrorPageData struct {
	Error          string
	Host           string
	CurrentContext string
}

func (r *TemplateRenderer) RenderErrorPage(w io.Writer, d ErrorPageData) {
	_ = r.tmpl.ExecuteTemplate(w, "error.html", d)
}
