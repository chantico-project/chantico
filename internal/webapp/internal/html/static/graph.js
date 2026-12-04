const REFRESH_INTERVAL_MS = 5000;

const graphAPI = "/api/graph";

let searchedNode = "";

function graphURL(node) {
  const params = new URLSearchParams({ namespace: Containers.namespaceSelect.value });
  if (node !== "") {
    params.set("node", node);
  }
  return `${graphAPI}?${params}`;
}

function setSearchStatus(message) {
  Containers.searchStatus.textContent = message;
  Containers.searchInput.setAttribute("aria-invalid", message === "" ? "false" : "true");
}

const cssValues = window.getComputedStyle(document.documentElement);
const cssToken = (name) => cssValues.getPropertyValue(name).trim();
const cssNumber = (name) => parseFloat(cssToken(name));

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


const Containers = {
  namespaceSelect: document.getElementById("namespace"),
  searchForm: document.getElementById("node-search"),
  searchInput: document.getElementById("node-search-input"),
  searchClear: document.getElementById("node-search-clear"),
  searchStatus: document.getElementById("node-search-status"),
  suggestionList: document.getElementById("node-suggestions"),
  newResourceDetails: document.getElementById("new-resource-details"),
  newResourceContent: document.getElementById("new-resource-content"),
  divider: document.getElementById("divider"),
  graphPane: document.getElementById("graph"),
  layout: document.querySelector(".layout"),
}



const cy = window.cytoscape({
  container: Containers.graphPane,
  style: [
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
  ],
  layout: LAYOUT.initial,
  wheelSensitivity: INTERACTION.wheelSensitivity,
});

// Node interaction logic
cy.on("mouseover", "node", (event) => event.target.addClass("hovered"));
cy.on("mouseout", "node", (event) => event.target.removeClass("hovered"));
cy.on("tap", "node", (event) => selectNode(event.target));
cy.on("dblclick", "node", (event) => {
  Containers.searchInput.value = event.target.data("label");
  runSearch(event.target.data("label"));
});
cy.on("dblclick", (event) => {
  if (event.target === cy) {
    Containers.searchInput.value = "";
    runSearch("");
  }
});
cy.on("zoom", updateLabelSize);

function selectNode(node) {
  cy.nodes(".selected").removeClass("selected");
  node.addClass("selected");
  document.body.dispatchEvent(
    new window.CustomEvent("node-selected", { bubbles: true, detail: { id: node.id() } }),
  );
}

function updateLabelSize() {
  cy.nodes().style("font-size", STYLE.node.labelFontSize / cy.zoom());
}

// Resizing logic
Containers.divider.addEventListener("pointerdown", (event) => {
  Containers.divider.setPointerCapture(event.pointerId);
  Containers.divider.addEventListener("pointermove", resizePanes);
});
Containers.divider.addEventListener("pointerup", (event) => {
  Containers.divider.releasePointerCapture(event.pointerId);
  Containers.divider.removeEventListener("pointermove", resizePanes);
  cy.resize();
});

function resizePanes(event) {
  const rect = Containers.layout.getBoundingClientRect();
  const fraction = (event.clientX - rect.left) / rect.width;
  const clamped = Math.min(INTERACTION.maxPaneFraction, Math.max(INTERACTION.minPaneFraction, fraction));
  Containers.graphPane.style.flexBasis = `${clamped * 100}%`;
}

// Graph update logic
async function refreshGraph(node = searchedNode, isSearch = false) {
  const response = await window.fetch(graphURL(node));
  if (response.status === 404 && node !== "") {
    if (isSearch) {
      setSearchStatus(`No node named "${node}" in ${Containers.namespaceSelect.value}`);
    } else if (node === searchedNode) {
      setSearchStatus(`Node "${node}" no longer exists in ${Containers.namespaceSelect.value}`);
      searchedNode = "";
      Containers.searchInput.value = "";
    }
    return false;
  }
  if (!response.ok) {
    return false;
  }
  if (isSearch) {
    searchedNode = node;
  }
  setSearchStatus("");
  const { nodes = [], edges = [] } = await response.json();

  const incomingIds = new Set([
    ...nodes.map((element) => element.data.id),
    ...edges.map((element) => element.data.id),
  ]);

  let changed = false;

  cy.elements().forEach((element) => {
    if (!incomingIds.has(element.id())) {
      element.remove();
      changed = true;
    }
  });

  nodes.forEach((element) => {
    const existing = cy.getElementById(element.data.id);
    if (existing.empty()) {
      cy.add({ group: "nodes", data: element.data });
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
    if (cy.getElementById(element.data.id).empty()) {
      cy.add({ group: "edges", data: element.data });
      changed = true;
    }
  });

  if (changed) {
    cy.layout(LAYOUT.tree).run();
    updateLabelSize();
  }
  return true;
}

async function runSearch(name) {
  const ok = await refreshGraph(name, true);
  if (ok) {
    cy.fit(undefined, 20);
  }
}

function loadNewResource() {
  if (Containers.namespaceSelect.value === "") {
    Containers.newResourceContent.innerHTML = "<p>Select a namespace first.</p>";
    return;
  }
  htmx.ajax("GET", "/api/nodes/new", {
    target: Containers.newResourceContent,
    swap: "innerHTML",
    values: { namespace: Containers.namespaceSelect.value },
  });
}

function closeNewResource() {
  Containers.newResourceDetails.open = false;
}

Containers.newResourceDetails.addEventListener("toggle", () => {
  if (Containers.newResourceDetails.open) {
    loadNewResource();
  }
});

document.body.addEventListener("node-selected", () => {
  closeNewResource();
});

document.body.addEventListener("htmx:beforeSwap", (event) => {
  const xhr = event.detail.xhr;
  if (xhr.status < 400 || event.detail.requestConfig.path !== "/api/nodes") {
    return;
  }
  event.detail.shouldSwap = false;
  const error = document.getElementById("new-node-error");
  if (error) {
    error.textContent = xhr.responseText.trim();
  }
});

Containers.searchForm.addEventListener("submit", (event) => {
  event.preventDefault();
  const label = Containers.searchInput.value.trim();
  runSearch(label).then(() => {
    const node = cy.nodes().filter((candidate) => candidate.data("label") === label);
    if (node.nonempty()) {
      selectNode(node.first());
    }
  });
});

Containers.searchClear.addEventListener("click", () => {
  Containers.searchInput.value = "";
  clearSuggestions();
  runSearch("");
});

function clearSuggestions() {
  Containers.suggestionList.replaceChildren();
}

Containers.namespaceSelect.addEventListener("change", () => {
  searchedNode = "";
  Containers.searchInput.value = "";
  setSearchStatus("");
  clearSuggestions();
  refreshGraph();
});

// main
refreshGraph();
window.setInterval(() => refreshGraph(), REFRESH_INTERVAL_MS);
