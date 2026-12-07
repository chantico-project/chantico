// helper functions
const cssToken = (name) => cssValues.getPropertyValue(name).trim();
const cssNumber = (name) => parseFloat(cssToken(name));

// constants
const REFRESH_INTERVAL_MS = 5000;
const API = {
  graph: "/api/graph",
  nodes: "/api/nodes",
  newNode: "/api/nodes/new",
};
const cssValues = window.getComputedStyle(document.documentElement);
const STYLE = {
  node: {
    color: cssToken("--graph-node-color"),
    labelColor: cssToken("--graph-node-label-color"),
    size: cssNumber("--graph-node-size"),
    labelMargin: cssNumber("--graph-node-label-margin"),
    labelFontSize: cssNumber("--graph-label-font-size"),
  },
  hovered: { color: cssToken("--graph-node-hovered-color") },
  selected: { color: cssToken("--graph-node-selected-color") },
  faulty: { color: cssToken("--graph-node-faulty-color") },
  pending: { color: cssToken("--graph-node-pending-color") },
  ok: { color: cssToken("--graph-node-ok-color") },
  edge: {
    width: cssNumber("--graph-edge-width"),
    color: cssToken("--graph-edge-color"),
  },
};

const LAYOUT = {
  initial: { name: "random" },
  tree: { name: "breadthfirst", directed: true, spacingFactor: 1.2, padding: 20 },
};

const INTERACTION = {
  wheelSensitivity: 0.2,
  minPaneFraction: 0.1,
  maxPaneFraction: 0.9,
};

const GRAPH_STYLE = [
  {
    selector: "node",
    style: {
      "label": "",
      "background-color": STYLE.node.color,
      "color": STYLE.node.labelColor,
      "text-valign": "bottom",
      "text-margin-y": STYLE.node.labelMargin,
      "width": STYLE.node.size,
      "height": STYLE.node.size,
    },
  },
  {
    selector: "node[type = 'pdu']",
    style: { "shape": "rectangle" },
  },
  {
    selector: "node[type = 'baremetal']",
    style: { "shape": "star" },
  },
  {
    selector: "node[type = 'vm']",
    style: { "shape": "hexagon" },
  },
  {
    selector: "node[type = 'kubernetes']",
    style: { "shape": "diamond" },
  },
  {
    selector: "node[type = 'heat']",
    style: { "shape": "triangle" },
  },
  {
    selector: "node[status = 'ok']",
    style: { "background-color": STYLE.ok.color },
  },
  {
    selector: "node[status = 'faulty']",
    style: { "background-color": STYLE.faulty.color },
  },
  {
    selector: "node[status = 'pending']",
    style: { "background-color": STYLE.pending.color },
  },
  {
    selector: "node.hovered",
    style: {
      "label": "data(label)",
      "background-color": STYLE.hovered.color,
    },
  },
  {
    selector: "node.selected",
    style: {
      "label": "data(label)",
      "background-color": STYLE.selected.color,
    },
  },
  {
    selector: "edge",
    style: {
      "width": STYLE.edge.width,
      "line-color": STYLE.edge.color,
      "target-arrow-color": STYLE.edge.color,
      "target-arrow-shape": "triangle",
      "curve-style": "bezier",
    },
  },
];

// Object definitions
class NodeSearch {
  constructor({ form, input, clearButton, status, suggestions }) {
    this.form = form;
    this.input = input;
    this.clearButton = clearButton;
    this.status = status;
    this.suggestions = suggestions;
    this.node = "";
  }

  setStatus(message) {
    this.status.textContent = message;
    this.input.setAttribute("aria-invalid", message === "" ? "false" : "true");
  }

  clearSuggestions() {
    this.suggestions.replaceChildren();
  }

  reset() {
    this.node = "";
    this.input.value = "";
    this.setStatus("");
    this.clearSuggestions();
  }

  init({ onSubmit, onClear }) {
    this.form.addEventListener("submit", (event) => {
      event.preventDefault();
      onSubmit(this.input.value.trim());
    });
    this.clearButton.addEventListener("click", () => {
      this.input.value = "";
      this.clearSuggestions();
      onClear();
    });
  }
}

class NewResourcePanel {
  constructor({ details, content, namespaceSelect }) {
    this.details = details;
    this.content = content;
    this.namespaceSelect = namespaceSelect;
  }

  load() {
    if (this.namespaceSelect.value === "") {
      this.content.innerHTML = "<p>Select a namespace first.</p>";
      return;
    }
    htmx.ajax("GET", API.newNode, {
      target: this.content,
      swap: "innerHTML",
      values: { namespace: this.namespaceSelect.value },
    });
  }

  close() {
    this.details.open = false;
  }

  init() {
    if (!this.details) {
      return;
    }
    this.onToggle = () => {
      if (this.details.open) {
        this.load();
      }
    };
    this.onNodeSelected = () => this.close();
    this.details.addEventListener("toggle", this.onToggle);
    document.body.addEventListener("node-selected", this.onNodeSelected);
  }

  dispose() {
    if (!this.details) {
      return;
    }
    this.details.removeEventListener("toggle", this.onToggle);
    document.body.removeEventListener("node-selected", this.onNodeSelected);
  }
}

class PaneDivider {
  constructor({ divider, layout, graphPane, onResized }) {
    this.divider = divider;
    this.layout = layout;
    this.graphPane = graphPane;
    this.onResized = onResized;
    this.resize = this.resize.bind(this);
  }

  resize(event) {
    const rect = this.layout.getBoundingClientRect();
    const fraction = (event.clientX - rect.left) / rect.width;
    const clamped = Math.min(INTERACTION.maxPaneFraction, Math.max(INTERACTION.minPaneFraction, fraction));
    this.graphPane.style.flexBasis = `${clamped * 100}%`;
  }

  init() {
    this.divider.addEventListener("pointerdown", (event) => {
      this.divider.setPointerCapture(event.pointerId);
      this.divider.addEventListener("pointermove", this.resize);
    });
    this.divider.addEventListener("pointerup", (event) => {
      this.divider.releasePointerCapture(event.pointerId);
      this.divider.removeEventListener("pointermove", this.resize);
      this.onResized();
    });
  }
}

class GraphView {
  constructor({ container, namespaceSelect, nodeSearch }) {
    this.namespaceSelect = namespaceSelect;
    this.nodeSearch = nodeSearch;
    this.cy = window.cytoscape({
      container,
      style: GRAPH_STYLE,
      layout: LAYOUT.initial,
      wheelSensitivity: INTERACTION.wheelSensitivity,
    });
  }

  graphURL(node) {
    const params = new URLSearchParams({ namespace: this.namespaceSelect.value });
    if (node !== "") {
      params.set("node", node);
    }
    return `${API.graph}?${params}`;
  }

  selectNode(node) {
    this.cy.nodes(".selected").removeClass("selected");
    node.addClass("selected");
    document.body.dispatchEvent(
      new window.CustomEvent("node-selected", { bubbles: true, detail: { id: node.id() } }),
    );
  }

  updateLabelSize() {
    this.cy.nodes().style("font-size", STYLE.node.labelFontSize / this.cy.zoom());
  }

  async refresh(node = this.nodeSearch.node, isSearch = false) {
    const namespace = this.namespaceSelect.value;
    const response = await window.fetch(this.graphURL(node));
    if (response.status === 404 && node !== "") {
      if (isSearch) {
        this.nodeSearch.setStatus(`No node named "${node}" in ${namespace}`);
      } else if (node === this.nodeSearch.node) {
        this.nodeSearch.setStatus(`Node "${node}" no longer exists in ${namespace}`);
        this.nodeSearch.node = "";
        this.nodeSearch.input.value = "";
      }
      return false;
    }
    if (!response.ok) {
      return false;
    }
    if (isSearch) {
      this.nodeSearch.node = node;
    }
    this.nodeSearch.setStatus("");
    const { nodes = [], edges = [] } = await response.json();

    const incomingIds = new Set([
      ...nodes.map((element) => element.data.id),
      ...edges.map((element) => element.data.id),
    ]);

    let changed = false;

    this.cy.elements().forEach((element) => {
      if (!incomingIds.has(element.id())) {
        element.remove();
        changed = true;
      }
    });

    nodes.forEach((element) => {
      const existing = this.cy.getElementById(element.data.id);
      if (existing.empty()) {
        this.cy.add({ group: "nodes", data: element.data });
        changed = true;
        return;
      }
      for (const [key, value] of Object.entries(element.data)) {
        if (existing.data(key) !== value) {
          existing.data(key, value);
        }
      }
    });

    edges.forEach((element) => {
      if (this.cy.getElementById(element.data.id).empty()) {
        this.cy.add({ group: "edges", data: element.data });
        changed = true;
      }
    });

    if (changed) {
      this.cy.layout(LAYOUT.tree).run();
      this.updateLabelSize();
    }
    return true;
  }

  async runSearch(name) {
    const ok = await this.refresh(name, true);
    if (ok) {
      this.cy.fit(undefined, 20);
    }
  }

  submitSearch(label) {
    this.runSearch(label).then(() => {
      const node = this.cy.nodes().filter((candidate) => candidate.data("label") === label);
      if (node.nonempty()) {
        this.selectNode(node.first());
      }
    });
  }

  init() {
    this.cy.on("mouseover", "node", (event) => event.target.addClass("hovered"));
    this.cy.on("mouseout", "node", (event) => event.target.removeClass("hovered"));
    this.cy.on("tap", "node", (event) => this.selectNode(event.target));
    this.cy.on("dblclick", "node", (event) => {
      this.nodeSearch.input.value = event.target.data("label");
      this.runSearch(event.target.data("label"));
    });
    this.cy.on("dblclick", (event) => {
      if (event.target === this.cy) {
        this.nodeSearch.input.value = "";
        this.runSearch("");
      }
    });
    this.cy.on("zoom", () => this.updateLabelSize());
    this.namespaceSelect.addEventListener("change", () => {
      this.nodeSearch.reset();
      this.refresh();
    });
  }
}

class HtmxErrors {
  constructor({ path, errorTarget }) {
    this.path = path;
    this.errorTarget = errorTarget;
  }

  init() {
    document.body.addEventListener("htmx:beforeSwap", (event) => {
      const xhr = event.detail.xhr;
      if (xhr.status < 400 || event.detail.requestConfig.path !== this.path) {
        return;
      }
      event.detail.shouldSwap = false;
      const error = document.getElementById(this.errorTarget);
      if (error) {
        error.textContent = xhr.responseText.trim();
      }
    });
  }
}

class GraphTool {
  constructor() {
    this.mounted = null;
  }

  mount() {
    const container = document.getElementById("graph");
    if (!container || this.mounted !== null) {
      return;
    }

    const namespaceSelect = document.getElementById("namespace");
    const nodeSearch = new NodeSearch({
      form: document.getElementById("node-search"),
      input: document.getElementById("node-search-input"),
      clearButton: document.getElementById("node-search-clear"),
      status: document.getElementById("node-search-status"),
      suggestions: document.getElementById("node-suggestions"),
    });
    const newResourcePanel = new NewResourcePanel({
      details: document.getElementById("new-resource-details"),
      content: document.getElementById("new-resource-content"),
      namespaceSelect,
    });
    const graph = new GraphView({ container, namespaceSelect, nodeSearch });
    const paneDivider = new PaneDivider({
      divider: document.getElementById("divider"),
      layout: document.querySelector(".layout"),
      graphPane: container,
      onResized: () => graph.cy.resize(),
    });

    graph.init();
    newResourcePanel.init();
    paneDivider.init();
    nodeSearch.init({
      onSubmit: (label) => graph.submitSearch(label),
      onClear: () => graph.runSearch(""),
    });

    graph.refresh();
    const timer = window.setInterval(() => graph.refresh(), REFRESH_INTERVAL_MS);
    this.mounted = { graph, newResourcePanel, timer };
  }

  unmount() {
    if (this.mounted === null) {
      return;
    }
    window.clearInterval(this.mounted.timer);
    this.mounted.graph.cy.destroy();
    this.mounted.newResourcePanel.dispose();
    this.mounted = null;
  }
}

const graphTool = new GraphTool();

const htmxErrors = new HtmxErrors({
  path: API.nodes,
  errorTarget: "new-node-error",
});

// main
htmxErrors.init();
document.body.addEventListener("htmx:beforeSwap", (event) => {
  if (event.detail.shouldSwap && event.detail.target?.id === "tool") {
    graphTool.unmount();
  }
});
document.body.addEventListener("htmx:afterSettle", () => graphTool.mount());
graphTool.mount();
