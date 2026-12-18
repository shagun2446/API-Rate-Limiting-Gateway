import { useEffect, useState } from "react";

import {
  LayoutDashboard,
  Users,
  KeyRound,
  Activity,
  SlidersHorizontal,
  Settings,
  Bell,
  Search,
  ShieldCheck,
  Zap,
  ArrowUpRight,
  Plus,
  Pencil,
  Trash2,
  X,
  RefreshCw,
  Copy,
} from "lucide-react";

import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
  BarChart,
  Bar,
  Legend,
  LineChart,
  Line,
} from "recharts";



const styles = {
  app: {
    minHeight: "100vh",
    display: "flex",
    background: "#0b1120",
    color: "#e5e7eb",
    fontFamily: "Inter, Arial, sans-serif",
  },
  sidebar: {
    width: "245px",
    minWidth: "245px",
    background: "#111827",
    borderRight: "1px solid #263244",
    padding: "28px 18px",
    display: "flex",
    flexDirection: "column",
  },
  logo: {
    fontSize: "23px",
    fontWeight: "800",
    color: "#fff",
    marginBottom: "42px",
  },
  navLabel: {
    color: "#64748b",
    fontSize: "11px",
    fontWeight: "700",
    letterSpacing: "1.5px",
    margin: "10px 0 14px 10px",
  },
  navItem: {
    display: "flex",
    alignItems: "center",
    gap: "13px",
    padding: "13px 12px",
    marginBottom: "7px",
    borderRadius: "9px",
    color: "#9ca3af",
    cursor: "pointer",
    fontSize: "14px",
  },
  activeNav: {
    background: "#1e3a5f",
    color: "#60a5fa",
  },
  main: {
    flex: 1,
    minWidth: 0,
    padding: "30px",
  },
  header: {
    display: "flex",
    justifyContent: "space-between",
    alignItems: "center",
    gap: "15px",
    flexWrap: "wrap",
    marginBottom: "32px",
  },
  title: {
    fontSize: "27px",
    fontWeight: "750",
    color: "#f9fafb",
    margin: 0,
  },
  subtitle: {
    color: "#94a3b8",
    fontSize: "13px",
    marginTop: "8px",
  },
  cardGrid: {
    display: "grid",
    gridTemplateColumns: "repeat(auto-fit, minmax(190px, 1fr))",
    gap: "18px",
    marginBottom: "25px",
  },
  card: {
    background: "#151f30",
    border: "1px solid #263244",
    borderRadius: "13px",
    padding: "22px",
  },
  cardTitle: {
    color: "#94a3b8",
    fontSize: "13px",
  },
  cardValue: {
    fontSize: "27px",
    fontWeight: "750",
    color: "#f8fafc",
    margin: "17px 0 10px",
  },
  live: {
    color: "#34d399",
    fontSize: "12px",
  },
  section: {
    background: "#151f30",
    border: "1px solid #263244",
    borderRadius: "13px",
    padding: "22px",
    marginBottom: "24px",
  },
  sectionTitle: {
    fontSize: "17px",
    fontWeight: "700",
    color: "#f8fafc",
    margin: "0 0 22px",
  },
  table: {
    width: "100%",
    borderCollapse: "collapse",
    textAlign: "left",
    fontSize: "13px",
  },
  th: {
    color: "#94a3b8",
    padding: "14px 12px",
    borderBottom: "1px solid #334155",
    whiteSpace: "nowrap",
  },
  td: {
    padding: "17px 12px",
    borderBottom: "1px solid #263244",
    color: "#cbd5e1",
    whiteSpace: "nowrap",
  },
};

const inputStyle = {
  width: "100%",
  padding: "12px",
  background: "#0b1120",
  border: "1px solid #334155",
  borderRadius: "8px",
  color: "#e5e7eb",
  outline: "none",
  fontSize: "13px",
};

const buttonStyle = {
  display: "inline-flex",
  alignItems: "center",
  justifyContent: "center",
  gap: "8px",
  padding: "10px 14px",
  border: "none",
  borderRadius: "8px",
  background: "#2563eb",
  color: "white",
  cursor: "pointer",
  fontSize: "13px",
  fontWeight: "600",
};

function normalizeClient(client) {
  return {
    id: client.id ?? client.ID,
    name: client.name ?? client.Name,
    email: client.email ?? client.Email,
    planId: client.plan_id ?? client.PlanID,
    planName: client.plan_name ?? client.PlanName ?? "Unknown",
    requestsPerMinute:
      client.requests_per_minute ?? client.RequestsPerMinute ?? 0,
    isActive: client.is_active ?? client.IsActive ?? true,
  };
}

function App() {
  const [active, setActive] = useState("Overview");
  const [overviewTraffic, setOverviewTraffic] = useState([]);
const [trafficLoading, setTrafficLoading] = useState(true);
const [trafficError, setTrafficError] = useState(false);
const [activity, setActivity] = useState([]);
const [activityLoading, setActivityLoading] = useState(true);
const [activityError, setActivityError] = useState("");


  const [metrics, setMetrics] = useState({
    totalRequests: 0,
    rateLimitBlocks: 0,
    avgLatency: 0,
    loading: true,
    error: false,
  });

  const [analyticsRange, setAnalyticsRange] = useState("1h");

const [analytics, setAnalytics] = useState({
  traffic: [],
  statusCodes: [],
  p50: 0,
  p95: 0,
  p99: 0,
  totalRequests: 0,
  successfulRequests: 0,
  failedRequests: 0,
  rateLimitBlocks: 0,
  loading: true,
  error: false,
});

  const [clients, setClients] = useState([]);
  const [clientsLoading, setClientsLoading] = useState(false);
  const [clientsError, setClientsError] = useState("");
  const [searchTerm, setSearchTerm] = useState("");

  // API Keys page state
const [apiKeys, setApiKeys] = useState([]);
const [apiKeysLoading, setApiKeysLoading] = useState(false);
const [apiKeysError, setApiKeysError] = useState("");
const [apiKeySearch, setApiKeySearch] = useState("");
const [apiKeyFilter, setApiKeyFilter] = useState("All");


    // Policy management states
  const [policies, setPolicies] = useState([]);
  const [policiesLoading, setPoliciesLoading] = useState(false);
  const [policiesError, setPoliciesError] = useState("");

  const [showPolicyForm, setShowPolicyForm] = useState(false);
  const [editingPolicy, setEditingPolicy] = useState(null);
  const [policySaving, setPolicySaving] = useState(false);
  const [policyError, setPolicyError] = useState("");

  const [policyForm, setPolicyForm] = useState({
    route_pattern: "",
    http_method: "GET",
    identity_type: "api_key",
    algorithm: "token_bucket",
    rate_limit: 10,
    window_seconds: 60,
    burst: 0,
    enabled: true,
  });

  // Header interaction states
const [showHeaderSearch, setShowHeaderSearch] = useState(false);
const [showNotifications, setShowNotifications] = useState(false);
const [showProfile, setShowProfile] = useState(false);
const [headerSearchTerm, setHeaderSearchTerm] = useState("");



  const [showForm, setShowForm] = useState(false);
  const [editingClient, setEditingClient] = useState(null);

  const [form, setForm] = useState({
    name: "",
    email: "",
    plan_id: "1",
  });

  const [saving, setSaving] = useState(false);
  const [actionError, setActionError] = useState("");
  const [notice, setNotice] = useState("");
  const [generatedKey, setGeneratedKey] = useState("");

  const [serviceHealth, setServiceHealth] = useState({
  postgres: "checking",
  redis: "checking",
  prometheus: "checking",
  grafana: "checking",
  lastChecked: null,
});

// Live infrastructure health checks
useEffect(() => {
  if (active !== "Settings") {
    return;
  }

  let cancelled = false;

  const checkServices = async () => {
    const updatedHealth = {
      postgres: "down",
      redis: "down",
      prometheus: "down",
      grafana: "down",
      lastChecked: new Date(),
    };

    // PostgreSQL and Redis
    try {
      const response = await fetch("/admin/health");
      const data = await response.json();

      updatedHealth.postgres =
        data.postgres === "up" ? "up" : "down";

      updatedHealth.redis =
        data.redis === "up" ? "up" : "down";
    } catch {
      updatedHealth.postgres = "down";
      updatedHealth.redis = "down";
    }

    // Prometheus
    try {
      const response = await fetch(
        "/prometheus-health/-/healthy"
      );

      updatedHealth.prometheus =
        response.ok ? "up" : "down";
    } catch {
      updatedHealth.prometheus = "down";
    }

    // Grafana
    try {
      const response = await fetch(
        "/grafana-health/api/health"
      );

      const data = await response.json();

      updatedHealth.grafana =
        response.ok && data.database === "ok"
          ? "up"
          : "down";
    } catch {
      updatedHealth.grafana = "down";
    }

    if (!cancelled) {
      setServiceHealth(updatedHealth);
    }
  };

  checkServices();

  const interval = setInterval(checkServices, 10000);

  return () => {
    cancelled = true;
    clearInterval(interval);
  };
}, [active]);


  const navItems = [
  { name: "Overview", icon: LayoutDashboard },
  { name: "Clients", icon: Users },
  { name: "API Keys", icon: KeyRound },
  { name: "Policies", icon: SlidersHorizontal },
  { name: "Analytics", icon: Activity },
  { name: "Settings", icon: Settings },
];

  // Fetch live Prometheus metrics
  useEffect(() => {
    let cancelled = false;

    const fetchMetrics = async () => {
      try {
        const queries = {
          totalRequests: "sum(gateway_http_requests_total)",
          rateLimitBlocks: "sum(gateway_rate_limit_rejected_total)",
          avgLatency:
            "histogram_quantile(0.95, sum by (le) (rate(gateway_http_request_duration_seconds_bucket[5m])))",
        };

        const results = await Promise.all(
          Object.entries(queries).map(async ([key, query]) => {
            const response = await fetch(
              `/prometheus/api/v1/query?query=${encodeURIComponent(query)}`
            );

            if (!response.ok) {
              throw new Error("Prometheus request failed");
            }

            const json = await response.json();

            if (json.status !== "success") {
              throw new Error("Prometheus query failed");
            }

            return [
              key,
              Number(json.data.result[0]?.value[1] || 0),
            ];
          })
        );

        if (!cancelled) {
          setMetrics({
            ...Object.fromEntries(results),
            loading: false,
            error: false,
          });
        }
      } catch {
        if (!cancelled) {
          setMetrics((previous) => ({
            ...previous,
            loading: false,
            error: true,
          }));
        }
      }
    };

    fetchMetrics();

    const interval = setInterval(fetchMetrics, 5000);

    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, []);

    // Fetch live Overview traffic from Prometheus
    // Fetch recent API activity from Gateway
useEffect(() => {
  let cancelled = false;

  const fetchActivity = async () => {
    try {
      const response = await fetch("/admin/activity");

      if (!response.ok) {
        throw new Error("Could not fetch API activity");
      }

      const data = await response.json();

      if (!cancelled) {
        setActivity(Array.isArray(data) ? data : []);
        setActivityError("");
        setActivityLoading(false);
      }
    } catch (error) {
  console.error("Activity fetch error:", error);

      if (!cancelled) {
        setActivityError("Could not load recent API activity.");
        setActivityLoading(false);
      }
    }
  };

  fetchActivity();

  const interval = setInterval(fetchActivity, 10000);

  return () => {
    cancelled = true;
    clearInterval(interval);
  };
}, []);

  useEffect(() => {
    let cancelled = false;

    const fetchOverviewTraffic = async () => {
      try {
        const end = Math.floor(Date.now() / 1000);
        const start = end - 300;

        const queries = {
          allowed:
            'sum(rate(gateway_http_requests_total{status=~"2.."}[1m]))',
          blocked:
            "sum(rate(gateway_rate_limit_rejected_total[1m]))",
        };

        const results = await Promise.all(
          Object.entries(queries).map(async ([key, query]) => {
            const response = await fetch(
              `/prometheus/api/v1/query_range?query=${encodeURIComponent(query)}&start=${start}&end=${end}&step=10`
            );

            if (!response.ok) {
              throw new Error("Traffic query failed");
            }

            const json = await response.json();

            if (json.status !== "success") {
              throw new Error("Prometheus query failed");
            }

            return [key, json.data.result[0]?.values || []];
          })
        );

        const resultMap = Object.fromEntries(results);
        const allowedData = resultMap.allowed;
        const blockedData = resultMap.blocked;

        const blockedMap = new Map(
          blockedData.map(([timestamp, value]) => [
            Number(timestamp),
            Number(value),
          ])
        );

        const traffic = allowedData.map(([timestamp, value]) => ({
          time: new Date(timestamp * 1000).toLocaleTimeString(
            "en-IN",
            {
              hour: "2-digit",
              minute: "2-digit",
              second: "2-digit",
            }
          ),
          allowed: Number(value),
          blocked: blockedMap.get(Number(timestamp)) || 0,
        }));

        if (!cancelled) {
          setOverviewTraffic(traffic);
          setTrafficLoading(false);
          setTrafficError(false);
        }
      } catch (error) {
        console.error("Overview traffic error:", error);

        if (!cancelled) {
          setTrafficLoading(false);
          setTrafficError(true);
        }
      }
    };

    fetchOverviewTraffic();

    const interval = setInterval(fetchOverviewTraffic, 10000);

    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, []);


    // Fetch live Analytics data from Prometheus
  useEffect(() => {
    let cancelled = false;

    const rangeConfig = {
      "1h": { duration: 60 * 60, window: "1h", step: 60 },
      "6h": { duration: 6 * 60 * 60, window: "6h", step: 300 },
      "24h": { duration: 24 * 60 * 60, window: "24h", step: 900 },
      "7d": { duration: 7 * 24 * 60 * 60, window: "7d", step: 3600 },
      "30d": { duration: 30 * 24 * 60 * 60, window: "30d", step: 14400 },
    };

    const fetchQuery = async (query) => {
      const response = await fetch(
        `/prometheus/api/v1/query?query=${encodeURIComponent(query)}`
      );

      if (!response.ok) {
        throw new Error("Prometheus query failed");
      }

      const json = await response.json();

      if (json.status !== "success") {
        throw new Error("Prometheus returned an error");
      }

      return json.data.result;
    };

    const fetchAnalytics = async () => {
      try {
        const config = rangeConfig[analyticsRange];
        const end = Math.floor(Date.now() / 1000);
        const start = end - config.duration;

        const trafficQuery =
          "sum(rate(gateway_http_requests_total[5m]))";

        const statusQuery =
          `sum by (status) (increase(gateway_http_requests_total[${config.window}]))`;

        const totalQuery =
          `sum(increase(gateway_http_requests_total[${config.window}]))`;

        const successQuery =
          `sum(increase(gateway_http_requests_total{status=~"2.."}[${config.window}]))`;

        const failedQuery =
          `sum(increase(gateway_http_requests_total{status=~"[45].."}[${config.window}]))`;

        const rejectedQuery =
          `sum(increase(gateway_rate_limit_rejected_total[${config.window}]))`;

        const latencyQuery = (quantile) =>
          `histogram_quantile(${quantile}, sum by (le) (rate(gateway_http_request_duration_seconds_bucket[5m])))`;

        const [
          trafficResponse,
          statusResponse,
          totalResponse,
          successResponse,
          failedResponse,
          rejectedResponse,
          p50Response,
          p95Response,
          p99Response,
        ] = await Promise.all([
          fetch(
            `/prometheus/api/v1/query_range?query=${encodeURIComponent(trafficQuery)}&start=${start}&end=${end}&step=${config.step}`
          ).then((response) => {
            if (!response.ok) throw new Error("Traffic query failed");
            return response.json();
          }),
          fetchQuery(statusQuery),
          fetchQuery(totalQuery),
          fetchQuery(successQuery),
          fetchQuery(failedQuery),
          fetchQuery(rejectedQuery),
          fetchQuery(latencyQuery(0.50)),
          fetchQuery(latencyQuery(0.95)),
          fetchQuery(latencyQuery(0.99)),
        ]);

        if (trafficResponse.status !== "success") {
          throw new Error("Traffic query failed");
        }

        const getValue = (result) =>
          Number(result[0]?.value?.[1] || 0);

        const traffic = (
          trafficResponse.data.result[0]?.values || []
        ).map(([timestamp, value]) => ({
          time: new Date(timestamp * 1000).toLocaleString(),
          requests: Number(value || 0),
        }));

        const statusCodes = statusResponse.map((item) => ({
          name: item.metric.status || "Unknown",
          value: Number(item.value?.[1] || 0),
        }));

        if (!cancelled) {
          setAnalytics({
            traffic,
            statusCodes,
            totalRequests: getValue(totalResponse),
            successfulRequests: getValue(successResponse),
            failedRequests: getValue(failedResponse),
            rateLimitBlocks: getValue(rejectedResponse),
            p50: getValue(p50Response),
            p95: getValue(p95Response),
            p99: getValue(p99Response),
            loading: false,
            error: false,
          });
        }
      } catch (error) {
        console.error("Analytics error:", error);

        if (!cancelled) {
          setAnalytics((previous) => ({
            ...previous,
            loading: false,
            error: true,
          }));
        }
      }
    };

    fetchAnalytics();

    const interval = setInterval(fetchAnalytics, 30000);

    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, [analyticsRange]);

  // Fetch real clients from PostgreSQL through Go API
  const fetchClients = async () => {
    setClientsLoading(true);
    setClientsError("");

    try {
      const response = await fetch("/admin/clients");

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Unable to load clients");
      }

      if (!Array.isArray(data)) {
        throw new Error("Invalid clients response");
      }

      setClients(data.map(normalizeClient));
    } catch (error) {
      setClientsError(error.message);
    } finally {
      setClientsLoading(false);
    }
  };

  // Fetch API keys from Go API
const fetchAPIKeys = async () => {
  setApiKeysLoading(true);
  setApiKeysError("");

  try {
    const response = await fetch("/admin/api-keys");
    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.error || "Unable to load API keys");
    }

    if (!Array.isArray(data)) {
      throw new Error("Invalid API keys response");
    }

    setApiKeys(data);
  } catch (error) {
    setApiKeysError(error.message);
  } finally {
    setApiKeysLoading(false);
  }
};
    // Fetch policies from Go API
  const fetchPolicies = async () => {
    setPoliciesLoading(true);
    setPoliciesError("");

    try {
      const response = await fetch("/admin/policies");
      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Unable to load policies");
      }

      if (!Array.isArray(data)) {
        throw new Error("Invalid policies response");
      }

      setPolicies(data);
    } catch (error) {
      setPoliciesError(error.message);
    } finally {
      setPoliciesLoading(false);
    }
  };

  useEffect(() => {
  if (active !== "Clients" && active !== "Overview") {
    return;
  }

  const timer = setTimeout(() => {
    fetchClients();
  }, 0);

  return () => clearTimeout(timer);
}, [active]);

  // Load policies when Policies page is opened
useEffect(() => {
  if (active !== "Policies") {
    return;
  }

  const timer = setTimeout(() => {
    fetchPolicies();
  }, 0);

  return () => clearTimeout(timer);
}, [active]);

// Load API keys when API Keys page is opened
useEffect(() => {
  if (active !== "API Keys") {
    return;
  }

  const timer = setTimeout(() => {
    fetchAPIKeys();
  }, 0);

  return () => clearTimeout(timer);
}, [active]);

  const formatMetric = (value) =>
    Number(value).toLocaleString("en-IN");

  const activeClients = clients.filter(
    (client) => client.isActive
  ).length;
  const topClients = clients
  .filter((client) => client.isActive)
  .slice()
  .sort(
    (a, b) =>
      b.requestsPerMinute - a.requestsPerMinute
  )
  .slice(0, 5);

  const stats = [
    {
      title: "Total Requests",
      value: metrics.loading
        ? "Loading..."
        : formatMetric(metrics.totalRequests),
      icon: Activity,
      color: "#60a5fa",
    },
    {
      title: "Active Clients",
      value: clientsLoading
        ? "Loading..."
        : formatMetric(activeClients),
      icon: Users,
      color: "#a78bfa",
    },
    {
      title: "Rate Limit Blocks",
      value: metrics.loading
        ? "Loading..."
        : formatMetric(metrics.rateLimitBlocks),
      icon: ShieldCheck,
      color: "#f87171",
    },
    {
      title: "P95 Latency",
      value: metrics.loading
        ? "Loading..."
        : `${(metrics.avgLatency * 1000).toFixed(2)} ms`,
      icon: Zap,
      color: "#fbbf24",
    },
  ];

  const filteredClients = clients.filter((client) => {
    const search = searchTerm.toLowerCase();

    return (
      String(client.id).includes(search) ||
      client.name?.toLowerCase().includes(search) ||
      client.email?.toLowerCase().includes(search) ||
      client.planName?.toLowerCase().includes(search)
    );
  });

  const openCreateForm = () => {
    setEditingClient(null);
    setForm({
      name: "",
      email: "",
      plan_id: "1",
    });
    setActionError("");
    setShowForm(true);
  };

  const openEditForm = (client) => {
    setEditingClient(client);
    setForm({
      name: client.name,
      email: client.email,
      plan_id: String(client.planId),
    });
    setActionError("");
    setShowForm(true);
  };

  const handleFormSubmit = async (event) => {
    event.preventDefault();

    setSaving(true);
    setActionError("");
    setNotice("");
    setGeneratedKey("");

    try {
      const isEditing = Boolean(editingClient);

      const url = isEditing
        ? `/admin/clients/${editingClient.id}`
        : "/admin/clients";

      const response = await fetch(url, {
        method: isEditing ? "PUT" : "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          name: form.name.trim(),
          email: form.email.trim(),
          plan_id: Number(form.plan_id),
        }),
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Operation failed");
      }

      setShowForm(false);

      if (!isEditing && data.api_key) {
        setGeneratedKey(data.api_key);
      }

      setNotice(
        isEditing
          ? "Client updated successfully."
          : "Client created successfully."
      );

      await fetchClients();
    } catch (error) {
      setActionError(error.message);
    } finally {
      setSaving(false);
    }
  };

  const deactivateClient = async (client) => {
    const confirmed = window.confirm(
      `Are you sure you want to deactivate ${client.name}?`
    );

    if (!confirmed) return;

    setNotice("");
    setActionError("");

    try {
      const response = await fetch(
        `/admin/clients/${client.id}`,
        {
          method: "DELETE",
        }
      );

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Unable to deactivate client");
      }

      setNotice(data.message || "Client deactivated successfully.");

      await fetchClients();
    } catch (error) {
      setActionError(error.message);
    }
  };

  const rotateClientKey = async (client) => {
    const confirmed = window.confirm(
      `Rotate API key for ${client.name}? The old key will stop working.`
    );

    if (!confirmed) return;

    setNotice("");
    setActionError("");

    try {
      const response = await fetch(
        `/admin/clients/${client.id}/rotate-key`,
        {
          method: "POST",
        }
      );

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Unable to rotate API key");
      }

      setGeneratedKey(data.api_key);
      setNotice("API key rotated successfully.");
    } catch (error) {
      setActionError(error.message);
    }
  };

  // Revoke an individual API key
const revokeAPIKey = async (key) => {
  const confirmed = window.confirm(
    `Are you sure you want to revoke this API key for ${key.client_name}? This action cannot be undone.`
  );

  if (!confirmed) return;

  setApiKeysError("");

  try {
    const response = await fetch(
      `/admin/api-keys/${key.id}/revoke`,
      {
        method: "POST",
      }
    );

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.error || "Unable to revoke API key");
    }

    await fetchAPIKeys();
  } catch (error) {
    setApiKeysError(error.message);
  }
};

// Filter and search API keys
const filteredAPIKeys = apiKeys.filter((key) => {
  const search = apiKeySearch.toLowerCase();

  const matchesSearch =
    key.client_name?.toLowerCase().includes(search) ||
    key.client_email?.toLowerCase().includes(search) ||
    key.key_prefix?.toLowerCase().includes(search);

  const matchesFilter =
    apiKeyFilter === "All" ||
    (apiKeyFilter === "Active" && key.is_active) ||
    (apiKeyFilter === "Revoked" && !key.is_active);

  return matchesSearch && matchesFilter;
});

    // Open form to create a new policy
  const openCreatePolicyForm = () => {
    setEditingPolicy(null);
    setPolicyForm({
      route_pattern: "",
      http_method: "GET",
      identity_type: "api_key",
      algorithm: "token_bucket",
      rate_limit: 10,
      window_seconds: 60,
      burst: 0,
      enabled: true,
    });
    setPolicyError("");
    setShowPolicyForm(true);
  };

  // Open form to edit an existing policy
  const openEditPolicyForm = (policy) => {
    setEditingPolicy(policy);
    setPolicyForm({
      route_pattern: policy.route_pattern || "",
      http_method: policy.http_method || "GET",
      identity_type: policy.identity_type || "api_key",
      algorithm: policy.algorithm || "token_bucket",
      rate_limit: Number(policy.rate_limit) || 10,
      window_seconds: Number(policy.window_seconds) || 60,
      burst: Number(policy.burst) || 0,
      enabled: Boolean(policy.enabled),
    });
    setPolicyError("");
    setShowPolicyForm(true);
  };

  // Create or update a policy
  const handlePolicySubmit = async (event) => {
    event.preventDefault();

    setPolicySaving(true);
    setPolicyError("");
    setNotice("");
    setActionError("");

    try {
      const isEditing = Boolean(editingPolicy);

      const url = isEditing
        ? `/admin/policies/${editingPolicy.id}`
        : "/admin/policies";

      const response = await fetch(url, {
        method: isEditing ? "PUT" : "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          ...policyForm,
          rate_limit: Number(policyForm.rate_limit),
          window_seconds: Number(policyForm.window_seconds),
          burst: Number(policyForm.burst),
        }),
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Unable to save policy");
      }

      setNotice(
        isEditing
          ? "Policy updated successfully."
          : "Policy created successfully."
      );

      setShowPolicyForm(false);
      setEditingPolicy(null);

      await fetchPolicies();
    } catch (error) {
      setPolicyError(error.message);
    } finally {
      setPolicySaving(false);
    }
  };

  // Delete a policy
  const deletePolicy = async (policy) => {
    const confirmed = window.confirm(
      `Are you sure you want to delete the policy for ${policy.route_pattern}?`
    );

    if (!confirmed) return;

    setNotice("");
    setActionError("");
    setPolicyError("");

    try {
      const response = await fetch(
        `/admin/policies/${policy.id}`,
        {
          method: "DELETE",
        }
      );

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Unable to delete policy");
      }

      setNotice(data.message || "Policy deleted successfully.");

      await fetchPolicies();
    } catch (error) {
      setPolicyError(error.message);
    }
  };

  const copyKey = async () => {
  if (!generatedKey) {
    setActionError("No API key available to copy.");
    return;
  }

  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(generatedKey);
    } else {
      const textArea = document.createElement("textarea");
      textArea.value = generatedKey;
      textArea.style.position = "fixed";
      textArea.style.opacity = "0";
      document.body.appendChild(textArea);
      textArea.select();

      const copied = document.execCommand("copy");
      document.body.removeChild(textArea);

      if (!copied) {
        throw new Error("Clipboard copy failed.");
      }
    }

    setActionError("");
    setNotice("API key copied successfully!");
  } catch {
  setActionError("Unable to copy API key. Please try again.");
}
};
  const policyLabelStyle = {
    display: "grid",
    gap: "7px",
    color: "#cbd5e1",
    fontSize: "13px",
    fontWeight: 500,
  };

  const policyInputStyle = {
    width: "100%",
    padding: "11px 12px",
    borderRadius: "7px",
    border: "1px solid #374151",
    background: "#0b1220",
    color: "#f4f5fa",
    outline: "none",
    fontSize: "13px",
  };

  return (
    <div style={styles.app}>
      <style>{`
        * { box-sizing: border-box; }
        body { margin: 0; }
        button { font-family: inherit; }
        .nav-item:hover { background: #1e293b; color: white; }
        .table-wrap { overflow-x: auto; }

        .metric-icon {
          width: 42px;
          height: 42px;
          border-radius: 10px;
          display: flex;
          align-items: center;
          justify-content: center;
          background: #263244;
        }

        .status-success {
          color: #34d399;
          background: #064e3b;
          padding: 6px 9px;
          border-radius: 6px;
          font-size: 11px;
        }

        .status-blocked {
          color: #fca5a5;
          background: #7f1d1d;
          padding: 6px 9px;
          border-radius: 6px;
          font-size: 11px;
        }

        .action-button {
          background: transparent;
          border: 1px solid #334155;
          color: #cbd5e1;
          padding: 7px;
          border-radius: 6px;
          cursor: pointer;
          margin-right: 5px;
        }

        .action-button:hover {
          background: #263244;
          color: white;
        }

        .form-label {
          display: block;
          color: #94a3b8;
          font-size: 12px;
          margin-bottom: 8px;
        }

        .client-form-group {
          margin-bottom: 18px;
        }

        @media (max-width: 760px) {
          .sidebar {
            width: 68px !important;
            min-width: 68px !important;
            padding: 20px 9px !important;
          }

          .brand-text, .nav-text, .nav-label {
            display: none !important;
          }

          .main-content {
            padding: 18px !important;
          }
        }
      `}</style>

      {/* Sidebar */}
      <aside className="sidebar" style={styles.sidebar}>
        <div style={styles.logo}>
          <span style={{ color: "#60a5fa" }}>◆</span>{" "}
          <span className="brand-text">GateFlow</span>
        </div>

        <div className="nav-label" style={styles.navLabel}>
          MAIN MENU
        </div>

        {navItems.map((item) => {
          const Icon = item.icon;
          const selected = active === item.name;

          return (
            <div
              key={item.name}
              className="nav-item"
              onClick={() => {
                setActive(item.name);
                setNotice("");
                setActionError("");
              }}
              style={{
                ...styles.navItem,
                ...(selected ? styles.activeNav : {}),
              }}
            >
              <Icon size={19} />
              <span className="nav-text">{item.name}</span>
            </div>
          );
        })}

        <div
          style={{
            marginTop: "auto",
            color: "#64748b",
            fontSize: "12px",
          }}
        >
          <ShieldCheck
            size={17}
            style={{
              verticalAlign: "middle",
              marginRight: "8px",
            }}
          />
          Gateway Protected
        </div>
      </aside>

      {/* Main Content */}
      <main className="main-content" style={styles.main}>
        <header style={styles.header}>
  <div>
    <h1 style={styles.title}>{active}</h1>
    <p style={styles.subtitle}>
      Monitor and manage your API gateway.
    </p>
  </div>

  <div
    style={{
      display: "flex",
      alignItems: "center",
      gap: "17px",
      position: "relative",
    }}
  >
    {/* Search Button */}
    <button
      onClick={() => {
        setShowHeaderSearch(!showHeaderSearch);
        setShowNotifications(false);
        setShowProfile(false);
      }}
      title="Search dashboard"
      style={{
        background: "transparent",
        border: "none",
        cursor: "pointer",
        display: "flex",
        alignItems: "center",
      }}
    >
      <Search size={19} color="#94a3b8" />
    </button>

    {/* Search Dropdown */}
    {showHeaderSearch && (
      <div
        style={{
          position: "absolute",
          top: "48px",
          right: "90px",
          width: "260px",
          background: "#172337",
          border: "1px solid #334155",
          borderRadius: "10px",
          padding: "14px",
          zIndex: 100,
          boxShadow: "0 10px 30px rgba(0,0,0,0.3)",
        }}
      >
        <input
          autoFocus
          type="text"
          placeholder="Search pages..."
          value={headerSearchTerm}
          onChange={(e) => setHeaderSearchTerm(e.target.value)}
          style={{
            width: "100%",
            boxSizing: "border-box",
            padding: "10px",
            background: "#0f172a",
            color: "#fff",
            border: "1px solid #334155",
            borderRadius: "7px",
            outline: "none",
          }}
        />

        <div style={{ marginTop: "10px" }}>
          {navItems
            .filter((item) =>
              item.name.toLowerCase().includes(
                headerSearchTerm.toLowerCase()
              )
            )
            .map((item) => (
              <button
                key={item.name}
                onClick={() => {
                  setActive(item.name);
                  setShowHeaderSearch(false);
                  setHeaderSearchTerm("");
                }}
                style={{
                  display: "block",
                  width: "100%",
                  padding: "10px",
                  textAlign: "left",
                  background: "transparent",
                  color: "#cbd5e1",
                  border: "none",
                  cursor: "pointer",
                  borderRadius: "6px",
                }}
              >
                {item.name}
              </button>
            ))}

          {navItems.filter((item) =>
            item.name.toLowerCase().includes(
              headerSearchTerm.toLowerCase()
            )
          ).length === 0 && (
            <p style={{ color: "#94a3b8", fontSize: "13px" }}>
              No pages found.
            </p>
          )}
        </div>
      </div>
    )}

    {/* Notification Button */}
    <button
      onClick={() => {
        setShowNotifications(!showNotifications);
        setShowHeaderSearch(false);
        setShowProfile(false);
      }}
      title="Notifications"
      style={{
        background: "transparent",
        border: "none",
        cursor: "pointer",
        display: "flex",
        alignItems: "center",
      }}
    >
      <Bell size={19} color="#94a3b8" />
    </button>

    {/* Notifications Dropdown */}
    {showNotifications && (
      <div
        style={{
          position: "absolute",
          top: "48px",
          right: "45px",
          width: "260px",
          background: "#172337",
          border: "1px solid #334155",
          borderRadius: "10px",
          padding: "16px",
          zIndex: 100,
          boxShadow: "0 10px 30px rgba(0,0,0,0.3)",
        }}
      >
        <h3 style={{ color: "#fff", margin: "0 0 12px" }}>
          Notifications
        </h3>

        <div
          style={{
            padding: "12px",
            background: "#0f172a",
            borderRadius: "8px",
            color: "#cbd5e1",
            fontSize: "13px",
          }}
        >
          <strong style={{ color: "#60a5fa" }}>
            Gateway Monitoring
          </strong>

          <p style={{ marginBottom: 0 }}>
            {metrics.loading
              ? "Loading monitoring data..."
              : `${metrics.rateLimitBlocks} rate-limit rejections recorded.`}
          </p>
        </div>
      </div>
    )}

    {/* Profile Button */}
    <button
      onClick={() => {
        setShowProfile(!showProfile);
        setShowHeaderSearch(false);
        setShowNotifications(false);
      }}
      title="Admin profile"
      style={{
        width: "37px",
        height: "37px",
        borderRadius: "50%",
        background: "#2563eb",
        color: "#fff",
        display: "grid",
        placeItems: "center",
        fontWeight: "700",
        border: "none",
        cursor: "pointer",
      }}
    >
      A
    </button>

    {/* Profile Dropdown */}
    {showProfile && (
      <div
        style={{
          position: "absolute",
          top: "48px",
          right: 0,
          width: "220px",
          background: "#172337",
          border: "1px solid #334155",
          borderRadius: "10px",
          padding: "16px",
          zIndex: 100,
          boxShadow: "0 10px 30px rgba(0,0,0,0.3)",
        }}
      >
        <div
          style={{
            display: "flex",
            alignItems: "center",
            gap: "10px",
            marginBottom: "12px",
          }}
        >
          <div
            style={{
              width: "38px",
              height: "38px",
              borderRadius: "50%",
              background: "#2563eb",
              display: "grid",
              placeItems: "center",
              color: "#fff",
              fontWeight: "700",
            }}
          >
            A
          </div>

          <div>
            <strong style={{ color: "#fff" }}>
              Admin
            </strong>
            <p
              style={{
                color: "#94a3b8",
                fontSize: "12px",
                margin: "3px 0 0",
              }}
            >
              GateFlow Dashboard
            </p>
          </div>
        </div>

        <div
          style={{
            borderTop: "1px solid #334155",
            paddingTop: "12px",
            color: "#94a3b8",
            fontSize: "12px",
          }}
        >
          Administrator Profile
        </div>
      </div>
    )}
  </div>
</header>

        {/* Overview Page */}
        {active === "Overview" && (
          <>
            <div style={styles.cardGrid}>
              {stats.map((stat) => {
                const Icon = stat.icon;

                return (
                  <div key={stat.title} style={styles.card}>
                    <div
                      style={{
                        display: "flex",
                        justifyContent: "space-between",
                        alignItems: "center",
                      }}
                    >
                      <span style={styles.cardTitle}>
                        {stat.title}
                      </span>

                      <div className="metric-icon">
                        <Icon size={21} color={stat.color} />
                      </div>
                    </div>

                    <div style={styles.cardValue}>
                      {stat.value}
                    </div>

                    <div style={styles.live}>
                      <ArrowUpRight
                        size={14}
                        style={{ verticalAlign: "middle" }}
                      />{" "}
                      {metrics.error &&
                      stat.title !== "Active Clients"
                        ? "Unavailable"
                        : stat.title === "Active Clients"
                          ? "Live database data"
                          : "Live Prometheus data"}
                    </div>
                  </div>
                );
              })}
            </div>

            {metrics.error && (
              <div
                style={{
                  ...styles.section,
                  color: "#fca5a5",
                  fontSize: "13px",
                }}
              >
                Could not fetch live metrics. Check Prometheus.
              </div>
            )}

                        <section style={styles.section}>
              <div style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                flexWrap: "wrap",
                gap: "12px",
                marginBottom: "20px",
              }}>
                <div>
                  <h2 style={styles.sectionTitle}>
                    Live API Traffic
                  </h2>
                  <p style={{
                    color: "#94a3b8",
                    fontSize: "12px",
                    margin: "-12px 0 0",
                  }}>
                    Allowed requests vs rate-limit blocks · Last 5 minutes
                  </p>
                </div>

                <span style={{
                  color: "#34d399",
                  fontSize: "12px",
                  fontWeight: "600",
                }}>
                  ● LIVE
                </span>
              </div>

              {trafficLoading ? (
                <p style={{ color: "#94a3b8", fontSize: "13px" }}>
                  Loading live traffic...
                </p>
              ) : trafficError ? (
                <p style={{ color: "#fca5a5", fontSize: "13px" }}>
                  Could not fetch traffic data. Check Prometheus.
                </p>
              ) : overviewTraffic.length === 0 ? (
                <p style={{ color: "#94a3b8", fontSize: "13px" }}>
                  No traffic data available yet.
                </p>
              ) : (
                <div style={{ width: "100%", height: "280px" }}>
                  <ResponsiveContainer width="100%" height="100%">
                    <LineChart data={overviewTraffic}>
                      <CartesianGrid
                        stroke="#263244"
                        strokeDasharray="4 4"
                        vertical={false}
                      />

                      <XAxis
                        dataKey="time"
                        stroke="#64748b"
                        tick={{
                          fill: "#94a3b8",
                          fontSize: 10,
                        }}
                        minTickGap={25}
                      />

                      <YAxis
                        stroke="#64748b"
                        tick={{
                          fill: "#94a3b8",
                          fontSize: 11,
                        }}
                      />

                      <Tooltip
                        contentStyle={{
                          background: "#111827",
                          border: "1px solid #334155",
                          borderRadius: "8px",
                          color: "#fff",
                        }}
                      />

                      <Legend />

                      <Line
                        type="monotone"
                        dataKey="allowed"
                        name="Allowed Requests"
                        stroke="#34d399"
                        strokeWidth={2.5}
                        dot={false}
                        activeDot={{ r: 5 }}
                      />

                      <Line
                        type="monotone"
                        dataKey="blocked"
                        name="Rate-Limit Blocks"
                        stroke="#f87171"
                        strokeWidth={2.5}
                        dot={false}
                        activeDot={{ r: 5 }}
                      />
                    </LineChart>
                  </ResponsiveContainer>
                </div>
              )}
            </section>

                        <section style={styles.section}>
              <div style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                flexWrap: "wrap",
                gap: "12px",
                marginBottom: "20px",
              }}>
                <div>
                  <h2 style={styles.sectionTitle}>
                    Top Clients
                  </h2>
                  <p style={{
                    color: "#94a3b8",
                    fontSize: "12px",
                    margin: "-12px 0 0",
                  }}>
                    Active clients and their configured rate limits.
                  </p>
                </div>

                <span style={{
                  color: "#60a5fa",
                  fontSize: "12px",
                  fontWeight: "600",
                }}>
                  {activeClients} Active Clients
                </span>
              </div>

              {clientsLoading ? (
                <p style={{ color: "#94a3b8" }}>
                  Loading clients...
                </p>
              ) : clientsError ? (
                <p style={{ color: "#f87171" }}>
                  Unable to load clients: {clientsError}
                </p>
              ) : topClients.length === 0 ? (
                <p style={{ color: "#94a3b8" }}>
                  No active clients found.
                </p>
              ) : (
                <div className="table-wrap">
  <table style={styles.table}>
    <thead>
      <tr>
        {[
          "REQUEST ID",
          "METHOD",
          "ENDPOINT",
          "STATUS",
          "LATENCY",
          "TIME",
        ].map((heading) => (
          <th key={heading} style={styles.th}>
            {heading}
          </th>
        ))}
      </tr>
    </thead>

    <tbody>
      {activityLoading ? (
        <tr>
          <td colSpan="6" style={styles.td}>
            Loading recent activity...
          </td>
        </tr>
      ) : activityError ? (
        <tr>
          <td colSpan="6" style={styles.td}>
            {activityError}
          </td>
        </tr>
      ) : activity.length === 0 ? (
        <tr>
          <td colSpan="6" style={styles.td}>
            No API activity yet. Send a request through the gateway.
          </td>
        </tr>
      ) : (
        activity.map((row) => (
          <tr key={row.request_id}>
            <td style={styles.td}>
              {row.request_id?.slice(0, 12) || "-"}
            </td>

            <td style={styles.td}>{row.method}</td>

            <td style={styles.td}>{row.path}</td>

            <td style={styles.td}>
              <span
                className={
                  row.status >= 400
                    ? "status-blocked"
                    : "status-success"
                }
              >
                {row.status}
              </span>
            </td>

            <td style={styles.td}>
              {Number(row.latency_ms).toFixed(2)} ms
            </td>

            <td style={styles.td}>
              {new Date(row.timestamp).toLocaleTimeString("en-IN")}
            </td>
          </tr>
        ))
      )}
    </tbody>
  </table>
</div>

              )}
            </section>

          </>
        )}

        {/* Clients Page */}
        {active === "Clients" && (
          <>
            <section style={styles.section}>
              <div
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  flexWrap: "wrap",
                  gap: "15px",
                  marginBottom: "22px",
                }}
              >
                <div>
                  <h2 style={styles.sectionTitle}>
                    Client Management
                  </h2>

                  <p
                    style={{
                      color: "#94a3b8",
                      fontSize: "12px",
                      margin: "-12px 0 0",
                    }}
                  >
                    Manage registered API clients.
                  </p>
                </div>

                <div style={{ display: "flex", gap: "10px" }}>
                  <button
                    style={{
                      ...buttonStyle,
                      background: "#263244",
                    }}
                    onClick={fetchClients}
                    disabled={clientsLoading}
                  >
                    <RefreshCw size={15} />
                    Refresh
                  </button>

                  <button
                    style={buttonStyle}
                    onClick={openCreateForm}
                  >
                    <Plus size={16} />
                    Add Client
                  </button>
                </div>
              </div>

              <div
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: "10px",
                  marginBottom: "20px",
                  background: "#0b1120",
                  border: "1px solid #334155",
                  borderRadius: "8px",
                  padding: "0 12px",
                }}
              >
                <Search size={17} color="#64748b" />

                <input
                  value={searchTerm}
                  onChange={(event) =>
                    setSearchTerm(event.target.value)
                  }
                  placeholder="Search by name, email, ID or plan..."
                  style={{
                    ...inputStyle,
                    border: "none",
                    background: "transparent",
                  }}
                />
              </div>

              {clientsLoading && (
                <p style={{ color: "#94a3b8", fontSize: "13px" }}>
                  Loading clients from database...
                </p>
              )}

              {clientsError && (
                <div
                  style={{
                    color: "#fca5a5",
                    padding: "14px",
                    background: "#3f1d27",
                    borderRadius: "8px",
                    fontSize: "13px",
                  }}
                >
                  {clientsError}
                </div>
              )}

              {!clientsLoading &&
                !clientsError &&
                filteredClients.length === 0 && (
                  <p
                    style={{
                      color: "#94a3b8",
                      fontSize: "13px",
                    }}
                  >
                    No clients found.
                  </p>
                )}

              {!clientsLoading &&
                !clientsError &&
                filteredClients.length > 0 && (
                  <div className="table-wrap">
                    <table style={styles.table}>
                      <thead>
                        <tr>
                          {[
                            "ID",
                            "CLIENT NAME",
                            "EMAIL",
                            "PLAN",
                            "REQUEST LIMIT",
                            "STATUS",
                            "ACTIONS",
                          ].map((heading) => (
                            <th key={heading} style={styles.th}>
                              {heading}
                            </th>
                          ))}
                        </tr>
                      </thead>

                      <tbody>
                        {filteredClients.map((client) => (
                          <tr key={client.id}>
                            <td style={styles.td}>
                              #{client.id}
                            </td>

                            <td style={styles.td}>
                              {client.name}
                            </td>

                            <td style={styles.td}>
                              {client.email}
                            </td>

                            <td style={styles.td}>
                              <span
                                style={{
                                  color: "#93c5fd",
                                  background: "#1e3a5f",
                                  padding: "6px 9px",
                                  borderRadius: "6px",
                                }}
                              >
                                {client.planName}
                              </span>
                            </td>

                            <td style={styles.td}>
                              {client.requestsPerMinute}/min
                            </td>

                            <td style={styles.td}>
                              <span
                                className={
                                  client.isActive
                                    ? "status-success"
                                    : "status-blocked"
                                }
                              >
                                {client.isActive
                                  ? "Active"
                                  : "Inactive"}
                              </span>
                            </td>

                            <td style={styles.td}>
                              <button
                                className="action-button"
                                title="Edit client"
                                onClick={() =>
                                  openEditForm(client)
                                }
                              >
                                <Pencil size={15} />
                              </button>

                              <button
                                className="action-button"
                                title="Rotate API key"
                                onClick={() =>
                                  rotateClientKey(client)
                                }
                                disabled={!client.isActive}
                              >
                                <RefreshCw size={15} />
                              </button>

                              <button
                                className="action-button"
                                title="Deactivate client"
                                onClick={() =>
                                  deactivateClient(client)
                                }
                                disabled={!client.isActive}
                              >
                                <Trash2 size={15} />
                              </button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
            </section>
          </>
        )}

        {/* API Keys Page */}
{active === "API Keys" && (
  <section style={styles.section}>
    <div style={{
      display: "flex",
      justifyContent: "space-between",
      alignItems: "center",
      marginBottom: "24px",
      flexWrap: "wrap",
      gap: "12px",
    }}>
      <div>
        <h2 style={styles.sectionTitle}>API Key Management</h2>
        <p style={{ color: "#94a3b8", fontSize: "13px", marginTop: "6px" }}>
          View, search and manage client API keys.
        </p>
      </div>

      <button
        style={buttonStyle}
        onClick={fetchAPIKeys}
        disabled={apiKeysLoading}
      >
        <RefreshCw size={16} />
        {apiKeysLoading ? "Refreshing..." : "Refresh"}
      </button>
    </div>

    {/* Summary Cards */}
    <div style={{
      display: "grid",
      gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))",
      gap: "16px",
      marginBottom: "24px",
    }}>
      {[
        { label: "Total Keys", value: apiKeys.length },
        {
          label: "Active Keys",
          value: apiKeys.filter((key) => key.is_active).length,
        },
        {
          label: "Revoked Keys",
          value: apiKeys.filter((key) => !key.is_active).length,
        },
      ].map((item) => (
        <div
          key={item.label}
          style={{
            background: "#151f30",
            border: "1px solid #263244",
            borderRadius: "12px",
            padding: "20px",
          }}
        >
          <p style={{ color: "#94a3b8", fontSize: "13px" }}>
            {item.label}
          </p>
          <h2 style={{ fontSize: "26px", marginTop: "10px" }}>
            {item.value}
          </h2>
        </div>
      ))}
    </div>

    {/* Search and Filters */}
    <div style={{
      display: "flex",
      gap: "12px",
      flexWrap: "wrap",
      marginBottom: "20px",
    }}>
      <input
        type="text"
        placeholder="Search client or key prefix..."
        value={apiKeySearch}
        onChange={(e) => setApiKeySearch(e.target.value)}
        style={{
          ...inputStyle,
          flex: "1",
          minWidth: "220px",
        }}
      />

      {["All", "Active", "Revoked"].map((filter) => (
        <button
          key={filter}
          onClick={() => setApiKeyFilter(filter)}
          style={{
            ...buttonStyle,
            background:
              apiKeyFilter === filter ? "#2563eb" : "#151f30",
            border: "1px solid #263244",
          }}
        >
          {filter}
        </button>
      ))}
    </div>

    {/* Error */}
    {apiKeysError && (
      <p style={{ color: "#f87171", marginBottom: "16px" }}>
        {apiKeysError}
      </p>
    )}

    {/* API Keys Table */}
    <div style={{
      overflowX: "auto",
      background: "#151f30",
      border: "1px solid #263244",
      borderRadius: "12px",
    }}>
      <table style={{
        width: "100%",
        borderCollapse: "collapse",
        minWidth: "750px",
        textAlign: "left",
      }}>
        <thead>
          <tr style={{ borderBottom: "1px solid #263244" }}>
            {[
              "Client",
              "Key Prefix",
              "Created",
              "Last Used",
              "Status",
              "Action",
            ].map((heading) => (
              <th
                key={heading}
                style={{
                  padding: "16px",
                  color: "#94a3b8",
                  fontSize: "12px",
                  fontWeight: 600,
                }}
              >
                {heading}
              </th>
            ))}
          </tr>
        </thead>

        <tbody>
          {apiKeysLoading ? (
            <tr>
              <td colSpan="6" style={{ padding: "30px", textAlign: "center" }}>
                Loading API keys...
              </td>
            </tr>
          ) : filteredAPIKeys.length === 0 ? (
            <tr>
              <td colSpan="6" style={{ padding: "30px", textAlign: "center", color: "#94a3b8" }}>
                No API keys found.
              </td>
            </tr>
          ) : (
            filteredAPIKeys.map((key) => (
              <tr
                key={key.id}
                style={{ borderBottom: "1px solid #263244" }}
              >
                <td style={{ padding: "16px" }}>
                  <div style={{ fontWeight: 600 }}>
                    {key.client_name}
                  </div>
                  <div style={{ color: "#94a3b8", fontSize: "12px", marginTop: "4px" }}>
                    {key.client_email}
                  </div>
                </td>

                <td style={{ padding: "16px", fontFamily: "monospace" }}>
                  {key.key_prefix}...
                </td>

                <td style={{ padding: "16px", fontSize: "13px" }}>
                  {key.created_at
                    ? new Date(key.created_at).toLocaleDateString()
                    : "—"}
                </td>

                <td style={{ padding: "16px", fontSize: "13px" }}>
                  {key.last_used_at
                    ? new Date(key.last_used_at).toLocaleString()
                    : "Never"}
                </td>

                <td style={{ padding: "16px" }}>
                  <span style={{
                    color: key.is_active ? "#4ade80" : "#f87171",
                    background: key.is_active
                      ? "rgba(74,222,128,0.1)"
                      : "rgba(248,113,113,0.1)",
                    padding: "5px 10px",
                    borderRadius: "20px",
                    fontSize: "12px",
                  }}>
                    {key.is_active ? "Active" : "Revoked"}
                  </span>
                </td>

                <td style={{ padding: "16px" }}>
                  <button
                    onClick={() => revokeAPIKey(key)}
                    disabled={!key.is_active}
                    style={{
                      ...buttonStyle,
                      background: key.is_active ? "#7f1d1d" : "#263244",
                      color: key.is_active ? "#fecaca" : "#64748b",
                      opacity: key.is_active ? 1 : 0.6,
                      cursor: key.is_active ? "pointer" : "not-allowed",
                    }}
                  >
                    Revoke
                  </button>
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  </section>
)}
                {/* Policies Page */}
        {active === "Policies" && (
          <section style={styles.section}>
            {/* Header */}
            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                flexWrap: "wrap",
                gap: "15px",
                marginBottom: "24px",
              }}
            >
              <div>
                <h2 style={styles.sectionTitle}>
                  Rate Limiting Policies
                </h2>
                <p style={{ color: "#94a3b8", fontSize: "13px" }}>
                  Configure custom rate limits for API routes.
                </p>
              </div>

              <button
                style={buttonStyle}
                onClick={openCreatePolicyForm}
              >
                <Plus size={16} />
                Create Policy
              </button>
            </div>

            {/* Error */}
            {policiesError && (
              <div style={{ color: "#f87171", marginBottom: "16px" }}>
                {policiesError}
              </div>
            )}

            {policyError && (
              <div style={{ color: "#f87171", marginBottom: "16px" }}>
                {policyError}
              </div>
            )}

            {/* Policy Table */}
            {policiesLoading ? (
              <p style={{ color: "#94a3b8" }}>Loading policies...</p>
            ) : policies.length === 0 ? (
              <div style={{ color: "#94a3b8", padding: "24px 0" }}>
                No policies found. Create your first policy.
              </div>
            ) : (
              <div style={{ overflowX: "auto" }}>
                <table
                  style={{
                    width: "100%",
                    borderCollapse: "collapse",
                    minWidth: "850px",
                  }}
                >
                  <thead>
                    <tr style={{ color: "#94a3b8", textAlign: "left" }}>
                      {[
                        "Route",
                        "Method",
                        "Identity",
                        "Algorithm",
                        "Rate Limit",
                        "Window",
                        "Burst",
                        "Status",
                        "Actions",
                      ].map((heading) => (
                        <th
                          key={heading}
                          style={{
                            padding: "14px 12px",
                            borderBottom: "1px solid #293044",
                            fontSize: "12px",
                          }}
                        >
                          {heading}
                        </th>
                      ))}
                    </tr>
                  </thead>

                  <tbody>
                    {policies.map((policy) => (
                      <tr key={policy.id}>
                        <td style={{ padding: "14px 12px" }}>
                          {policy.route_pattern}
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          {policy.http_method}
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          {policy.identity_type}
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          {policy.algorithm}
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          {policy.rate_limit}
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          {policy.window_seconds}s
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          {policy.burst}
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          <span
                            style={{
                              color: policy.enabled ? "#4ade80" : "#f87171",
                              fontWeight: 600,
                            }}
                          >
                            {policy.enabled ? "Active" : "Disabled"}
                          </span>
                        </td>

                        <td style={{ padding: "14px 12px" }}>
                          <div style={{ display: "flex", gap: "8px" }}>
                            <button
                              className="action-button"
                              title="Edit policy"
                              onClick={() => openEditPolicyForm(policy)}
                            >
                              <Pencil size={15} />
                            </button>

                            <button
                              className="action-button"
                              title="Delete policy"
                              onClick={() => deletePolicy(policy)}
                            >
                              <Trash2 size={15} />
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            {/* Create / Edit Policy Form */}
            {showPolicyForm && (
              <div
                style={{
                  position: "fixed",
                  inset: 0,
                  background: "rgba(0,0,0,0.7)",
                  display: "flex",
                  justifyContent: "center",
                  alignItems: "center",
                  zIndex: 1000,
                  padding: "20px",
                  overflowY: "auto",
                }}
              >
                <div
                  style={{
                    background: "#151b2b",
                    border: "1px solid #293044",
                    borderRadius: "14px",
                    padding: "24px",
                    width: "100%",
                    maxWidth: "550px",
                    maxHeight: "90vh",
                    overflowY: "auto",
                  }}
                >
                  <div
                    style={{
                      display: "flex",
                      justifyContent: "space-between",
                      alignItems: "center",
                      marginBottom: "22px",
                    }}
                  >
                    <h3 style={{ color: "#f4f5fa" }}>
                      {editingPolicy ? "Edit Policy" : "Create Policy"}
                    </h3>

                    <button
                      className="action-button"
                      onClick={() => {
                        setShowPolicyForm(false);
                        setEditingPolicy(null);
                        setPolicyError("");
                      }}
                    >
                      <X size={18} />
                    </button>
                  </div>

                  <form onSubmit={handlePolicySubmit}>
                    <div
                      style={{
                        display: "grid",
                        gap: "15px",
                      }}
                    >
                      {/* Route */}
                      <label style={policyLabelStyle}>
                        Route Pattern
                        <input
                          required
                          type="text"
                          placeholder="/get"
                          value={policyForm.route_pattern}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              route_pattern: e.target.value,
                            })
                          }
                          style={policyInputStyle}
                        />
                      </label>

                      {/* HTTP Method */}
                      <label style={policyLabelStyle}>
                        HTTP Method
                        <select
                          value={policyForm.http_method}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              http_method: e.target.value,
                            })
                          }
                          style={policyInputStyle}
                        >
                          {["GET", "POST", "PUT", "PATCH", "DELETE", "*"].map(
                            (method) => (
                              <option key={method} value={method}>
                                {method}
                              </option>
                            )
                          )}
                        </select>
                      </label>

                      {/* Identity */}
                      <label style={policyLabelStyle}>
                        Identity Type
                        <select
                          value={policyForm.identity_type}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              identity_type: e.target.value,
                            })
                          }
                          style={policyInputStyle}
                        >
                          <option value="api_key">API Key</option>
                          <option value="ip">IP Address</option>
                        </select>
                      </label>

                      {/* Algorithm */}
                      <label style={policyLabelStyle}>
                        Rate Limiting Algorithm
                        <select
                          value={policyForm.algorithm}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              algorithm: e.target.value,
                            })
                          }
                          style={policyInputStyle}
                        >
                          <option value="token_bucket">Token Bucket</option>
                          <option value="fixed_window">Fixed Window</option>
                          <option value="sliding_window">Sliding Window</option>
                          <option value="leaky_bucket">Leaky Bucket</option>
                        </select>
                      </label>

                      {/* Rate Limit */}
                      <label style={policyLabelStyle}>
                        Rate Limit
                        <input
                          required
                          type="number"
                          min="1"
                          value={policyForm.rate_limit}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              rate_limit: e.target.value,
                            })
                          }
                          style={policyInputStyle}
                        />
                      </label>

                      {/* Window */}
                      <label style={policyLabelStyle}>
                        Window (Seconds)
                        <input
                          required
                          type="number"
                          min="1"
                          value={policyForm.window_seconds}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              window_seconds: e.target.value,
                            })
                          }
                          style={policyInputStyle}
                        />
                      </label>

                      {/* Burst */}
                      <label style={policyLabelStyle}>
                        Burst Capacity
                        <input
                          type="number"
                          min="0"
                          value={policyForm.burst}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              burst: e.target.value,
                            })
                          }
                          style={policyInputStyle}
                        />
                      </label>

                      {/* Enabled */}
                      <label
                        style={{
                          display: "flex",
                          alignItems: "center",
                          gap: "10px",
                          color: "#e2e8f0",
                          fontSize: "14px",
                        }}
                      >
                        <input
                          type="checkbox"
                          checked={policyForm.enabled}
                          onChange={(e) =>
                            setPolicyForm({
                              ...policyForm,
                              enabled: e.target.checked,
                            })
                          }
                        />
                        Enable this policy
                      </label>
                    </div>

                    {policyError && (
                      <p style={{ color: "#f87171", marginTop: "15px" }}>
                        {policyError}
                      </p>
                    )}

                    <div
                      style={{
                        display: "flex",
                        justifyContent: "flex-end",
                        gap: "10px",
                        marginTop: "24px",
                      }}
                    >
                      <button
                        type="button"
                        className="action-button"
                        onClick={() => {
                          setShowPolicyForm(false);
                          setEditingPolicy(null);
                          setPolicyError("");
                        }}
                      >
                        Cancel
                      </button>

                      <button
                        type="submit"
                        style={buttonStyle}
                        disabled={policySaving}
                      >
                        {policySaving
                          ? "Saving..."
                          : editingPolicy
                            ? "Update Policy"
                            : "Create Policy"}
                      </button>
                    </div>
                  </form>
                </div>
              </div>
            )}
          </section>
        )}

        {/* Analytics Page */}
{active === "Analytics" && (
  <div>
    {/* Page Header */}
    <div
      style={{
        display: "flex",
        justifyContent: "space-between",
        alignItems: "center",
        flexWrap: "wrap",
        gap: "15px",
        marginBottom: "24px",
      }}
    >
      <div>
        <h2 style={styles.sectionTitle}>API Analytics</h2>
        <p style={{ color: "#94a3b8", fontSize: "13px" }}>
          Monitor API traffic, performance and rate limiting.
        </p>
      </div>

      <select
        value={analyticsRange}
        onChange={(e) => setAnalyticsRange(e.target.value)}
        style={{
          background: "#151f30",
          color: "#e5e7eb",
          border: "1px solid #334155",
          borderRadius: "8px",
          padding: "10px 14px",
        }}
      >
        <option value="1h">Last 1 Hour</option>
        <option value="6h">Last 6 Hours</option>
        <option value="24h">Last 24 Hours</option>
        <option value="7d">Last 7 Days</option>
        <option value="30d">Last 30 Days</option>
      </select>
    </div>

    {analytics.loading && (
      <p style={{ color: "#94a3b8" }}>
        Loading analytics data...
      </p>
    )}

    {analytics.error && (
      <section style={styles.section}>
        <p style={{ color: "#f87171" }}>
          Unable to fetch analytics data from Prometheus.
          Check whether Prometheus and the gateway are running.
        </p>
        <button
          style={buttonStyle}
          onClick={() => setAnalyticsRange(analyticsRange)}
        >
          <RefreshCw size={15} /> Refresh
        </button>
      </section>
    )}

    {!analytics.loading && !analytics.error && (
      <>
        {/* Statistics Cards */}
        <div style={styles.cardGrid}>
          {[
            {
              title: "Total Requests",
              value: Math.round(analytics.totalRequests).toLocaleString(),
              color: "#60a5fa",
              icon: Activity,
            },
            {
              title: "Successful Requests",
              value: Math.round(analytics.successfulRequests).toLocaleString(),
              color: "#34d399",
              icon: ShieldCheck,
            },
            {
              title: "Failed Requests",
              value: Math.round(analytics.failedRequests).toLocaleString(),
              color: "#f87171",
              icon: X,
            },
            {
              title: "Rate Limit Blocks",
              value: Math.round(analytics.rateLimitBlocks).toLocaleString(),
              color: "#fbbf24",
              icon: Zap,
            },
          ].map((item) => {
            const Icon = item.icon;

            return (
              <div key={item.title} style={styles.card}>
                <div
                  style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                  }}
                >
                  <span style={styles.cardTitle}>{item.title}</span>
                  <Icon size={20} color={item.color} />
                </div>

                <div
                  style={{
                    fontSize: "27px",
                    fontWeight: "750",
                    marginTop: "14px",
                    color: item.color,
                  }}
                >
                  {item.value}
                </div>
              </div>
            );
          })}
        </div>

        {/* Request Traffic */}
        <section style={styles.section}>
          <h3 style={styles.sectionTitle}>Request Traffic</h3>

          <div style={{ width: "100%", height: 300 }}>
            {analytics.traffic.length > 0 ? (
              <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={analytics.traffic}>
                  <defs>
                    <linearGradient
                      id="analyticsTrafficGradient"
                      x1="0"
                      y1="0"
                      x2="0"
                      y2="1"
                    >
                      <stop
                        offset="0%"
                        stopColor="#3b82f6"
                        stopOpacity={0.4}
                      />
                      <stop
                        offset="100%"
                        stopColor="#3b82f6"
                        stopOpacity={0.02}
                      />
                    </linearGradient>
                  </defs>

                  <CartesianGrid stroke="#263244" strokeDasharray="3 3" />
                  <XAxis
                    dataKey="time"
                    stroke="#94a3b8"
                    tick={{ fontSize: 10 }}
                    hide={analytics.traffic.length > 20}
                  />
                  <YAxis stroke="#94a3b8" />
                  <Tooltip
                    contentStyle={{
                      background: "#151f30",
                      border: "1px solid #334155",
                      borderRadius: "8px",
                    }}
                  />
                  <Area
                    type="monotone"
                    dataKey="requests"
                    stroke="#3b82f6"
                    fill="url(#analyticsTrafficGradient)"
                    strokeWidth={2}
                  />
                </AreaChart>
              </ResponsiveContainer>
            ) : (
              <p style={{ color: "#94a3b8" }}>
                No traffic data available for this period.
              </p>
            )}
          </div>
        </section>

        {/* Status Distribution */}
        <section style={styles.section}>
          <h3 style={styles.sectionTitle}>HTTP Status Distribution</h3>

          {analytics.statusCodes.length > 0 ? (
            <div style={{ width: "100%", height: 300 }}>
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={analytics.statusCodes}
                    dataKey="value"
                    nameKey="name"
                    cx="50%"
                    cy="50%"
                    outerRadius={105}
                    innerRadius={65}
                    paddingAngle={3}
                    label={({ name, value }) => `${name}: ${Math.round(value)}`}
                  >
                    {analytics.statusCodes.map((entry, index) => {
                      const colors = [
                        "#34d399",
                        "#60a5fa",
                        "#fbbf24",
                        "#f87171",
                        "#a78bfa",
                      ];

                      return (
                        <Cell
                          key={entry.name}
                          fill={colors[index % colors.length]}
                        />
                      );
                    })}
                  </Pie>

                  <Tooltip
                    contentStyle={{
                      background: "#151f30",
                      border: "1px solid #334155",
                    }}
                  />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </div>
          ) : (
            <p style={{ color: "#94a3b8" }}>
              No HTTP status data available.
            </p>
          )}
        </section>

        {/* Latency Statistics */}
        <section style={styles.section}>
          <h3 style={styles.sectionTitle}>API Response Latency</h3>

          <div style={styles.cardGrid}>
            {[
              { title: "P50 Latency", value: analytics.p50 },
              { title: "P95 Latency", value: analytics.p95 },
              { title: "P99 Latency", value: analytics.p99 },
            ].map((item) => (
              <div key={item.title} style={styles.card}>
                <p style={styles.cardTitle}>{item.title}</p>
                <h2 style={{ color: "#60a5fa", marginBottom: 0 }}>
                  {(item.value * 1000).toFixed(2)} ms
                </h2>
              </div>
            ))}
          </div>

          <div style={{ width: "100%", height: 250 }}>
            <ResponsiveContainer width="100%" height="100%">
              <LineChart
                data={[
                  { percentile: "P50", latency: analytics.p50 * 1000 },
                  { percentile: "P95", latency: analytics.p95 * 1000 },
                  { percentile: "P99", latency: analytics.p99 * 1000 },
                ]}
              >
                <CartesianGrid stroke="#263244" strokeDasharray="3 3" />
                <XAxis dataKey="percentile" stroke="#94a3b8" />
                <YAxis stroke="#94a3b8" />
                <Tooltip />
                <Line
                  type="monotone"
                  dataKey="latency"
                  stroke="#a78bfa"
                  strokeWidth={3}
                  dot={{ r: 5 }}
                />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </section>

        {/* HTTP Status Breakdown */}
        <section style={styles.section}>
          <h3 style={styles.sectionTitle}>HTTP Status Breakdown</h3>

          <div style={{ width: "100%", height: 250 }}>
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={analytics.statusCodes}>
                <CartesianGrid stroke="#263244" strokeDasharray="3 3" />
                <XAxis dataKey="name" stroke="#94a3b8" />
                <YAxis stroke="#94a3b8" />
                <Tooltip />
                <Bar dataKey="value" fill="#3b82f6" radius={[5, 5, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </section>
      </>
    )}
  </div>
)}

{/* Settings Page */}
{active === "Settings" && (
  <div style={{ display: "grid", gap: "20px" }}>

    {/* Header */}
    <section style={styles.section}>
      <h2 style={styles.sectionTitle}>System Settings</h2>
      <p style={{ color: "#94a3b8", fontSize: "13px" }}>
        View your API gateway configuration and infrastructure.
      </p>
    </section>

    {/* Gateway Configuration */}
    <section style={styles.section}>
      <h3 style={styles.sectionTitle}>Gateway Configuration</h3>

      <div style={{
        display: "grid",
        gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
        gap: "15px"
      }}>
        {[
          ["Application", "GateFlow API Gateway"],
          ["Server Port", "8080"],
          ["Backend URL", "https://httpbin.org"],
          ["Configuration", "configs/config.yaml"],
        ].map(([label, value]) => (
          <div key={label} style={{
            background: "#111c2e",
            padding: "16px",
            borderRadius: "8px",
            border: "1px solid #263244"
          }}>
            <p style={{ color: "#94a3b8", fontSize: "12px" }}>
              {label}
            </p>
            <h4 style={{ color: "#e2e8f0", fontSize: "14px" }}>
              {value}
            </h4>
          </div>
        ))}
      </div>
    </section>

    {/* Rate Limiting */}
    <section style={styles.section}>
      <h3 style={styles.sectionTitle}>Rate Limiting</h3>

      <div style={{
        display: "grid",
        gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
        gap: "15px"
      }}>
        {[
          ["Algorithm", "Token Bucket"],
          ["Default Capacity", "10 Requests"],
          ["Refill Rate", "1 Token / Second"],
          ["Storage", "Redis"],
        ].map(([label, value]) => (
          <div key={label} style={{
            background: "#111c2e",
            padding: "16px",
            borderRadius: "8px",
            border: "1px solid #263244"
          }}>
            <p style={{ color: "#94a3b8", fontSize: "12px" }}>
              {label}
            </p>
            <h4 style={{ color: "#e2e8f0", fontSize: "14px" }}>
              {value}
            </h4>
          </div>
        ))}
      </div>
    </section>

    {/* Infrastructure */}
    <section style={styles.section}>
      <h3 style={styles.sectionTitle}>Infrastructure</h3>

      <div style={{
        display: "grid",
        gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
        gap: "15px"
      }}>
        {[
          {
            name: "PostgreSQL",
            description: "Database Service",
            status: serviceHealth.postgres,
          },
          {
            name: "Redis",
            description: "Rate Limit Storage",
            status: serviceHealth.redis,
          },
          {
            name: "Prometheus",
            description: "Metrics Collection",
            status: serviceHealth.prometheus,
          },
          {
            name: "Grafana",
            description: "Monitoring Dashboard",
            status: serviceHealth.grafana,
          },
        ].map(({ name, description, status }) => (
          <div key={name} style={{
            background: "#111c2e",
            padding: "16px",
            borderRadius: "8px",
            border: "1px solid #263244"
          }}>
            <h4 style={{
              color: "#e2e8f0",
              fontSize: "14px",
              marginBottom: "8px"
            }}>
              {name}
            </h4>

            <p style={{
              color: "#94a3b8",
              fontSize: "12px",
              marginBottom: "12px"
            }}>
              {description}
            </p>

            <div style={{
              display: "flex",
              alignItems: "center",
              gap: "7px"
            }}>
              <span style={{
                width: "9px",
                height: "9px",
                borderRadius: "50%",
                background:
                  status === "up" ? "#34d399" :
                  status === "down" ? "#f87171" : "#fbbf24"
              }} />

              <span style={{
                color:
                  status === "up" ? "#34d399" :
                  status === "down" ? "#f87171" : "#fbbf24",
                fontSize: "12px",
                fontWeight: "600"
              }}>
                {status === "up" ? "Connected" :
                 status === "down" ? "Disconnected" : "Checking..."}
              </span>
            </div>
          </div>
        ))}
      </div>

      <p style={{
        color: "#64748b",
        fontSize: "11px",
        marginTop: "15px"
      }}>
        Last checked: {
          serviceHealth.lastChecked
            ? serviceHealth.lastChecked.toLocaleTimeString()
            : "Waiting for first check..."
        }
        {" "} | Auto-refresh: 10 seconds
      </p>
    </section>

    {/* Application Information */}
    <section style={styles.section}>
      <h3 style={styles.sectionTitle}>Application Information</h3>

      <div style={{ color: "#94a3b8", fontSize: "13px", lineHeight: 2 }}>
        <p>Application: GateFlow</p>
        <p>Type: API Rate Limiting Gateway</p>
        <p>Backend: Go</p>
        <p>Frontend: React + Vite</p>
        <p>Monitoring: Prometheus + Grafana</p>
      </div>
    </section>

  </div>
)}



        {/* Notifications */}
        {notice && (
          <div
            style={{
              ...styles.section,
              color: "#34d399",
              fontSize: "13px",
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
              gap: "10px",
            }}
          >
            {notice}
            <button
              className="action-button"
              onClick={() => setNotice("")}
            >
              <X size={15} />
            </button>
          </div>
        )}

        {actionError && (
          <div
            style={{
              ...styles.section,
              color: "#fca5a5",
              fontSize: "13px",
            }}
          >
            {actionError}
          </div>
        )}

        {/* Create / Edit Modal */}
        {showForm && (
          <div
            style={{
              position: "fixed",
              inset: 0,
              zIndex: 10,
              background: "rgba(0,0,0,0.75)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              padding: "20px",
            }}
          >
            <div
              style={{
                width: "100%",
                maxWidth: "440px",
                background: "#151f30",
                border: "1px solid #334155",
                borderRadius: "14px",
                padding: "25px",
              }}
            >
              <div
                style={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "center",
                  marginBottom: "24px",
                }}
              >
                <h2 style={{ margin: 0, fontSize: "19px" }}>
                  {editingClient
                    ? "Edit Client"
                    : "Add New Client"}
                </h2>

                <button
                  className="action-button"
                  onClick={() => setShowForm(false)}
                >
                  <X size={18} />
                </button>
              </div>

              <form onSubmit={handleFormSubmit}>
                <div className="client-form-group">
                  <label className="form-label">
                    Client Name
                  </label>

                  <input
                    style={inputStyle}
                    type="text"
                    required
                    maxLength={150}
                    value={form.name}
                    onChange={(event) =>
                      setForm({
                        ...form,
                        name: event.target.value,
                      })
                    }
                    placeholder="Enter client name"
                  />
                </div>

                <div className="client-form-group">
                  <label className="form-label">
                    Email Address
                  </label>

                  <input
                    style={inputStyle}
                    type="email"
                    required
                    maxLength={254}
                    value={form.email}
                    onChange={(event) =>
                      setForm({
                        ...form,
                        email: event.target.value,
                      })
                    }
                    placeholder="Enter email address"
                  />
                </div>

                <div className="client-form-group">
                  <label className="form-label">
                    Plan ID
                  </label>

                  <input
                    style={inputStyle}
                    type="number"
                    min="1"
                    required
                    value={form.plan_id}
                    onChange={(event) =>
                      setForm({
                        ...form,
                        plan_id: event.target.value,
                      })
                    }
                  />

                  <p
                    style={{
                      color: "#64748b",
                      fontSize: "11px",
                      marginTop: "7px",
                    }}
                  >
                    Enter an existing plan ID from your database.
                    For example: 1 = Free, 2 = Pro.
                  </p>
                </div>

                {actionError && (
                  <p
                    style={{
                      color: "#fca5a5",
                      fontSize: "12px",
                    }}
                  >
                    {actionError}
                  </p>
                )}

                <button
                  type="submit"
                  style={{
                    ...buttonStyle,
                    width: "100%",
                    opacity: saving ? 0.6 : 1,
                  }}
                  disabled={saving}
                >
                  {saving
                    ? "Saving..."
                    : editingClient
                      ? "Update Client"
                      : "Create Client"}
                </button>
              </form>
            </div>
          </div>
        )}

        {/* Newly Generated API Key */}
        {generatedKey && (
          <div
            style={{
              position: "fixed",
              inset: 0,
              zIndex: 20,
              background: "rgba(0,0,0,0.8)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              padding: "20px",
            }}
          >
            <div
              style={{
                width: "100%",
                maxWidth: "480px",
                background: "#151f30",
                border: "1px solid #334155",
                borderRadius: "14px",
                padding: "25px",
              }}
            >
              <h2
                style={{
                  fontSize: "19px",
                  color: "#34d399",
                }}
              >
                API Key Generated
              </h2>

              <p
                style={{
                  color: "#94a3b8",
                  fontSize: "13px",
                  lineHeight: 1.6,
                }}
              >
                Copy this key and store it securely. It may not
                be available again after closing this window.
              </p>

              <div
                style={{
                  display: "flex",
                  gap: "8px",
                  margin: "20px 0",
                }}
              >
                <input
                  readOnly
                  value={generatedKey}
                  style={inputStyle}
                />

                <button
                  style={buttonStyle}
                  onClick={copyKey}
                >
                  <Copy size={16} />
                </button>
              </div>
              {notice === "API key copied successfully!" && (
  <p
    style={{
      color: "#34d399",
      fontSize: "13px",
      marginTop: "10px",
      textAlign: "center",
    }}
  >
    ✓ API key copied successfully!
  </p>
)}

              <button
                style={{
                  ...buttonStyle,
                  width: "100%",
                  background: "#334155",
                }}
                onClick={() => setGeneratedKey("")}
              >
                Close
              </button>
            </div>
          </div>
        )}

        <footer
          style={{
            color: "#64748b",
            fontSize: "12px",
            textAlign: "center",
            padding: "10px",
          }}
        >
          GateFlow API Gateway Dashboard · Monitoring System
        </footer>
      </main>
    </div>
  );
}

export default App;