(() => {
  "use strict";

  const state = {
    version: "v1",
    orders: [],
    newIds: new Set(),
    v2Available: null,
    searchTimer: null,
  };

  const $ = (selector, root = document) => root.querySelector(selector);
  const $$ = (selector, root = document) => Array.from(root.querySelectorAll(selector));

  const els = {
    apiStatus: $("[data-api-status]"),
    apiStatusText: $("[data-api-status-text]"),
    healthValue: $("[data-health-value]"),
    healthNote: $("[data-health-note]"),
    readyValue: $("[data-ready-value]"),
    readyNote: $("[data-ready-note]"),
    latencyValue: $("[data-latency-value]"),
    latencyNote: $("[data-latency-note]"),
    form: $("#order-form"),
    formHint: $("[data-form-hint]"),
    formNote: $("[data-form-note]"),
    search: $("#search"),
    ordersBody: $("[data-orders-body]"),
    orderCount: $("[data-order-count]"),
    empty: $("[data-empty]"),
    v2Note: $("[data-v2-note]"),
    listSub: $("[data-list-sub]"),
    refresh: $("#refresh"),
    reloadOrders: $("#reload-orders"),
    explorerForm: $("#explorer-form"),
    explorerMethod: $("#explorer-method"),
    explorerPath: $("#explorer-path"),
    explorerBody: $("#explorer-body"),
  };

  function element(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    return node;
  }

  function updateLatency(ms, label) {
    els.latencyValue.textContent = `${ms} ms`;
    els.latencyNote.textContent = label;
  }

  function setDot(name, status, timeText) {
    const dot = $(`[data-endpoint-dot="${name}"]`);
    if (dot) dot.dataset.state = status;
    const time = $(`[data-endpoint-time="${name}"]`);
    if (time) time.textContent = timeText;
  }

  async function api(path, { method = "GET", body = null } = {}) {
    const controller = new AbortController();
    const timeout = window.setTimeout(() => controller.abort(), 8000);
    const started = performance.now();
    try {
      const response = await fetch(path, {
        method,
        headers: body ? { "Content-Type": "application/json" } : undefined,
        body: body ? JSON.stringify(body) : undefined,
        signal: controller.signal,
        cache: "no-store",
      });
      const text = await response.text();
      const ms = Math.round(performance.now() - started);
      let json = null;
      try {
        json = text ? JSON.parse(text) : null;
      } catch {
        json = null;
      }
      updateLatency(ms, `${method} ${path}`);
      return { ok: response.ok, status: response.status, ms, text, json, method, path };
    } catch (error) {
      const ms = Math.round(performance.now() - started);
      updateLatency(ms, `${method} ${path}`);
      const text = error.name === "AbortError"
        ? "Request timed out after 8 seconds."
        : `Network error: ${error.message}`;
      return { ok: false, status: 0, ms, text, json: null, method, path };
    } finally {
      window.clearTimeout(timeout);
    }
  }

  function pretty(result) {
    if (result.json !== null) return JSON.stringify(result.json, null, 2);
    return result.text || "(empty response)";
  }

  function setResponse(result, target) {
    const code = $(`[data-response-body="${target}"]`);
    const meta = $(`[data-response-meta="${target}"]`);
    if (code) code.textContent = pretty(result);
    if (meta) {
      const status = result.status ? `HTTP ${result.status}` : "network error";
      meta.textContent = `${result.method} ${result.path} · ${status} · ${result.ms} ms`;
    }
  }

  function errorText(result) {
    if (result.json && typeof result.json.error === "string") return result.json.error;
    if (result.json && result.json.error && result.json.error.message) {
      return result.json.error.message;
    }
    if (result.status) return `API returned HTTP ${result.status}.`;
    return result.text || "The request failed.";
  }

  function setFormNote(text, status) {
    els.formNote.textContent = text;
    if (status) {
      els.formNote.dataset.state = status;
    } else {
      delete els.formNote.dataset.state;
    }
  }

  function formatMoney(cents, currency) {
    const code = (currency || "USD").toUpperCase();
    const value = Number(cents || 0) / 100;
    try {
      return new Intl.NumberFormat(undefined, { style: "currency", currency: code }).format(value);
    } catch {
      return `${value.toFixed(2)} ${code}`;
    }
  }

  function formatDate(value) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "—";
    return new Intl.DateTimeFormat(undefined, {
      month: "short",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
    }).format(date);
  }

  function normalize(order) {
    if (state.version === "v1") {
      return {
        id: order.id,
        customer: order.customer_name,
        cents: order.amount_cents,
        currency: order.currency,
        status: order.status,
        createdAt: order.created_at,
      };
    }
    return {
      id: order.id,
      customer: order.customer && order.customer.name,
      cents: order.amount && order.amount.cents,
      currency: order.amount && order.amount.currency,
      status: order.status,
      createdAt: order.created_at,
    };
  }

  function renderOrders(orders) {
    els.ordersBody.replaceChildren();
    els.empty.hidden = orders.length > 0;
    els.orderCount.textContent = orders.length ? `(${orders.length})` : "";

    for (const raw of orders) {
      const order = normalize(raw);
      const row = document.createElement("tr");
      if (state.newIds.has(order.id)) row.className = "is-new";

      const idCell = document.createElement("td");
      const id = element("span", "ticket-id", String(order.id || "").slice(0, 8));
      id.title = order.id || "";
      idCell.append(id);

      const customer = element("td", "customer", order.customer || "—");
      customer.title = order.customer || "";

      const amount = element("td", "align-right amount", formatMoney(order.cents, order.currency));
      const status = document.createElement("td");
      status.append(element("span", "order-status", order.status || "unknown"));
      const created = element("td", "align-right created", formatDate(order.createdAt));

      row.append(idCell, customer, amount, status, created);
      els.ordersBody.append(row);
    }

    state.newIds.clear();
  }

  function showV2Unavailable() {
    els.v2Note.hidden = false;
    els.v2Note.textContent = "API v2 is not enabled on this build. v1 is still live; release 2.0.0 adds the /api/v2 contract.";
    setDot("v2", "warn", "404");
  }

  async function loadOrders({ quiet = false } = {}) {
    const query = els.search.value.trim();
    const params = new URLSearchParams();
    if (query) params.set(state.version === "v1" ? "q" : "search", query);
    const suffix = params.toString() ? `?${params.toString()}` : "";
    const path = `/api/${state.version}/orders${suffix}`;

    const result = await api(path);
    setDot("orders", result.ok ? "ok" : "bad", `${result.status || "—"} · ${result.ms} ms`);

    if (state.version === "v2") {
      state.v2Available = result.status !== 404 && result.ok;
      if (result.status === 404) {
        state.orders = [];
        renderOrders([]);
        showV2Unavailable();
        if (!quiet) setResponse(result, "desk-response");
        return;
      }
      els.v2Note.hidden = true;
      setDot("v2", "ok", `${result.status} · ${result.ms} ms`);
    }

    if (!result.ok) {
      state.orders = [];
      renderOrders([]);
      els.empty.hidden = false;
      els.empty.textContent = errorText(result);
      if (!quiet) setResponse(result, "desk-response");
      return;
    }

    const list = state.version === "v1"
      ? result.json && result.json.orders
      : result.json && result.json.data;

    state.orders = Array.isArray(list) ? list : [];
    renderOrders(state.orders);
    if (!state.orders.length) {
      els.empty.hidden = false;
      els.empty.textContent = query ? "No orders match this search." : "No orders yet. Create the first one.";
    }
    if (!quiet) setResponse(result, "desk-response");
  }

  async function refreshStatus() {
    els.apiStatus.dataset.state = "checking";
    els.apiStatusText.textContent = "Checking API";

    const [health, ready] = await Promise.all([api("/healthz"), api("/readyz")]);

    setDot("health", health.ok ? "ok" : "bad", `${health.status || "—"} · ${health.ms} ms`);
    setDot("ready", ready.ok ? "ok" : "bad", `${ready.status || "—"} · ${ready.ms} ms`);

    els.healthValue.textContent = health.ok ? "healthy" : "unreachable";
    els.healthNote.textContent = health.status ? `${health.status} · ${health.ms} ms` : health.text;
    els.readyValue.textContent = ready.ok ? "ready" : "not ready";
    els.readyNote.textContent = ready.status ? `${ready.status} · ${ready.ms} ms` : ready.text;

    if (health.ok && ready.ok) {
      els.apiStatus.dataset.state = "ok";
      els.apiStatusText.textContent = "API ready";
    } else if (health.ok) {
      els.apiStatus.dataset.state = "warn";
      els.apiStatusText.textContent = "Database not ready";
    } else {
      els.apiStatus.dataset.state = "bad";
      els.apiStatusText.textContent = "API unreachable";
    }
  }

  async function submitOrder(event) {
    event.preventDefault();
    const data = new FormData(els.form);
    const customer = String(data.get("customer") || "").trim();
    const amount = Number(data.get("amount"));
    const currency = String(data.get("currency") || "USD");

    if (!customer) {
      setFormNote("Enter a customer name.", "bad");
      return;
    }
    if (!Number.isInteger(amount) || amount <= 0) {
      setFormNote("Amount must be a positive whole number of cents.", "bad");
      return;
    }

    const payload = state.version === "v1"
      ? { customer_name: customer, amount_cents: amount, currency }
      : { customer: { name: customer }, amount: { cents: amount, currency } };

    const submit = $("[data-submit]", els.form);
    submit.disabled = true;
    submit.textContent = "Creating…";
    setFormNote("");

    try {
      const result = await api(`/api/${state.version}/orders`, { method: "POST", body: payload });
      setResponse(result, "desk-response");

      if (result.status === 404 && state.version === "v2") {
        showV2Unavailable();
        setFormNote("v2 is not enabled on this build. Switch to v1 or deploy 2.0.0.", "bad");
        return;
      }
      if (!result.ok) {
        setFormNote(errorText(result), "bad");
        return;
      }

      const id = (result.json && result.json.id)
        || (result.json && result.json.data && result.json.data.id)
        || "";
      if (id) state.newIds.add(id);
      setFormNote(`Order created${id ? ` · ${String(id).slice(0, 8)}` : ""}.`, "ok");
      els.form.elements.customer.value = "";
      await loadOrders({ quiet: true });
    } finally {
      submit.disabled = false;
      submit.textContent = "Create order";
    }
  }

  function setVersion(version) {
    state.version = version;
    $$("[data-version]").forEach((button) => {
      button.setAttribute("aria-pressed", String(button.dataset.version === version));
    });
    els.formHint.textContent = version === "v1"
      ? "Flat payload. This is the current production contract."
      : "Nested payload. Available from release 2.0.0; v1 stays unchanged.";
    els.search.placeholder = version === "v1" ? "Search customer" : "Search customer in v2";
    els.listSub.textContent = version === "v1"
      ? "Newest first, live from /api/v1/orders."
      : "Newest first, live from /api/v2/orders.";
    els.v2Note.hidden = true;
    loadOrders();
  }

  function setView(view, updateHash = true) {
    const title = $("[data-page-title]");
    if (title) title.textContent = view === "explorer" ? "API explorer" : "Dispatch desk";
    document.title = `Orders Lab — ${view === "explorer" ? "API explorer" : "Dispatch desk"}`;
    $$("[data-view]").forEach((button) => {
      const active = button.dataset.view === view;
      button.classList.toggle("is-active", active);
      if (active) {
        button.setAttribute("aria-current", "page");
      } else {
        button.removeAttribute("aria-current");
      }
    });
    $$("[data-view-panel]").forEach((panel) => {
      panel.hidden = panel.dataset.viewPanel !== view;
    });
    if (updateHash) {
      history.replaceState(null, "", view === "explorer" ? "#explorer" : "#desk");
    }
  }

  async function copyFrom(button) {
    const target = button.dataset.copy;
    const code = $(`[data-response-body="${target}"]`);
    if (!code) return;
    const original = button.textContent;
    let copied = false;
    try {
      await navigator.clipboard.writeText(code.textContent || "");
      copied = true;
    } catch {
      const area = document.createElement("textarea");
      area.value = code.textContent || "";
      area.style.position = "fixed";
      area.style.opacity = "0";
      document.body.append(area);
      area.select();
      try {
        copied = document.execCommand("copy");
      } catch {
        copied = false;
      } finally {
        area.remove();
      }
    }
    button.textContent = copied ? "Copied" : "Copy failed";
    window.setTimeout(() => {
      button.textContent = original;
    }, 1400);
  }

  function bind() {
    els.form.addEventListener("submit", submitOrder);

    $$("[data-version]").forEach((button) => {
      button.addEventListener("click", () => setVersion(button.dataset.version));
    });

    $$("[data-view]").forEach((button) => {
      button.addEventListener("click", () => setView(button.dataset.view));
    });

    els.search.addEventListener("input", () => {
      window.clearTimeout(state.searchTimer);
      state.searchTimer = window.setTimeout(() => loadOrders(), 300);
    });

    els.refresh.addEventListener("click", () => {
      refreshStatus();
      loadOrders();
    });

    els.reloadOrders.addEventListener("click", () => loadOrders());

    const syncExplorerMethod = () => {
      const isPost = els.explorerMethod.value === "POST";
      els.explorerBody.disabled = !isPost;
      els.explorerBody.style.opacity = isPost ? "1" : "0.55";
    };
    els.explorerMethod.addEventListener("change", syncExplorerMethod);
    syncExplorerMethod();

    els.explorerForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      const method = els.explorerMethod.value;
      const path = els.explorerPath.value.trim() || "/healthz";
      let body = null;
      if (method === "POST") {
        try {
          body = JSON.parse(els.explorerBody.value);
        } catch {
          setResponse({
            method,
            path,
            status: 0,
            ms: 0,
            text: "Request body is not valid JSON.",
            json: null,
          }, "explorer-response");
          return;
        }
      }
      const result = await api(path, { method, body });
      setResponse(result, "explorer-response");
    });

    $$("[data-copy]").forEach((button) => {
      button.addEventListener("click", () => copyFrom(button));
    });
  }

  bind();
  setView(window.location.hash === "#explorer" ? "explorer" : "desk", false);
  window.addEventListener("hashchange", () => {
    setView(window.location.hash === "#explorer" ? "explorer" : "desk", false);
  });
  refreshStatus();
  loadOrders();
})();
