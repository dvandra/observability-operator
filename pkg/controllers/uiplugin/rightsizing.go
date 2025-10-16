package uiplugin

import (
	"encoding/json"

	persesv1alpha1 "github.com/rhobs/perses-operator/api/v1alpha1"
	persesv1 "github.com/rhobs/perses/pkg/model/api/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// newACMRightsizingDashboard constructs a PersesDashboard from a JSON dashboard spec.
// It sanitizes embedded datasource names so that Perses can automatically use the
// default datasource available in the namespace.
func newACMRightsizingDashboard(namespace string) *persesv1alpha1.PersesDashboard {
	type dashboardWrapper struct {
		Spec persesv1.DashboardSpec `json:"spec"`
	}

	var wrapper dashboardWrapper
	_ = json.Unmarshal([]byte(acmRightsizingDashboardJSON), &wrapper)

	// remove explicit datasource names to rely on default datasource selection
	for _, panel := range wrapper.Spec.Panels {
		if panel == nil {
			continue
		}
		for i := range panel.Spec.Queries {
			plugin := panel.Spec.Queries[i].Spec.Plugin
			if plugin.Kind != "PrometheusTimeSeriesQuery" {
				continue
			}
			if plugin.Spec == nil {
				continue
			}
			if m, ok := plugin.Spec.(map[string]interface{}); ok {
				if ds, ok := m["datasource"].(map[string]interface{}); ok {
					// delete name if present; if datasource becomes empty, drop the field
					delete(ds, "name")
					if len(ds) == 0 {
						delete(m, "datasource")
					} else {
						m["datasource"] = ds
					}
				}
				plugin.Spec = m
			}
			panel.Spec.Queries[i].Spec.Plugin = plugin
		}
	}

	return &persesv1alpha1.PersesDashboard{
		TypeMeta: metav1.TypeMeta{
			APIVersion: persesv1alpha1.GroupVersion.String(),
			Kind:       "PersesDashboard",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "acm-rightsizing-namespace",
			Namespace: namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by": "observability-operator",
			},
		},
		Spec: persesv1alpha1.Dashboard{
			DashboardSpec: persesv1.DashboardSpec{
				Display:         wrapper.Spec.Display,
				Panels:          wrapper.Spec.Panels,
				Layouts:         wrapper.Spec.Layouts,
				Variables:       wrapper.Spec.Variables,
				Duration:        wrapper.Spec.Duration,
				RefreshInterval: wrapper.Spec.RefreshInterval,
			},
		},
	}
}

// The JSON below is a full Perses dashboard document; we only decode the `spec`.
// Avoid escaping by using a raw string literal.
const acmRightsizingDashboardJSON = `{
  "kind": "Dashboard",
  "metadata": {
    "name": "acm-rightsizing-namespace",
    "createdAt": "2025-09-24T10:16:11.247535Z",
    "updatedAt": "2025-09-24T10:16:11.247535Z",
    "version": 0,
    "project": "default"
  },
  "spec": {
    "display": {
      "name": "ACM Right-Sizing Namespace"
    },
    "panels": {
      "cpuTopNamespaces": {
        "kind": "Panel",
        "spec": {
          "display": {
            "name": "CPU Utilization of Top Namespaces"
          },
          "plugin": {
            "kind": "TimeSeriesChart",
            "spec": {
              "legend": {
                "mode": "list",
                "position": "bottom"
              },
              "yAxis": {
                "show": true,
                "label": "",
                "format": {
                  "unit": "percent-decimal"
                }
              },
              "visual": {
                "lineWidth": 1.25,
                "areaOpacity": 0.3,
                "pointRadius": 2.75,
                "connectNulls": true,
                "display": "line"
              },
              "thresholds": {}
            }
          },
          "queries": [
            {
              "kind": "TimeSeriesQuery",
              "spec": {
                "plugin": {
                  "kind": "PrometheusTimeSeriesQuery",
                  "spec": {
                    "query": "topk(20,\nsum by (namespace) (acm_rs:namespace:cpu_usage{cluster=\"$cluster\", profile=\"$profile\"})\n/\nsum by (namespace) (acm_rs:namespace:cpu_request{cluster=\"$cluster\", profile=\"$profile\"})\n)",
                    "seriesNameFormat": "{{namespace}}"
                  }
                }
              }
            }
          ]
        }
      },
      "memTopNamespaces": {
        "kind": "Panel",
        "spec": {
          "display": {
            "name": "Memory Utilization of Top Namespaces"
          },
          "plugin": {
            "kind": "TimeSeriesChart",
            "spec": {
              "legend": {
                "mode": "list",
                "position": "bottom"
              },
              "visual": {
                "lineWidth": 1.25,
                "areaOpacity": 0.2,
                "pointRadius": 2.75,
                "connectNulls": true
              },
              "yAxis": {
                "show": true,
                "label": "",
                "format": {
                  "unit": "percent-decimal"
                }
              }
            }
          },
          "queries": [
            {
              "kind": "TimeSeriesQuery",
              "spec": {
                "plugin": {
                  "kind": "PrometheusTimeSeriesQuery",
                  "spec": {
                    "query": "topk(\n  20,\n  sum by (namespace) (acm_rs:namespace:memory_usage{cluster=\"$cluster\", profile=\"$profile\"})\n  /\n  sum by (namespace) (acm_rs:namespace:memory_request{cluster=\"$cluster\", profile=\"$profile\"})\n)\n",
                    "seriesNameFormat": "{{namespace}}"
                  }
                }
              }
            }
          ]
        }
      },
      "CPUQuotaTable": {
        "kind": "Panel",
        "spec": {
          "display": {
            "name": "CPU Quota Table"
          },
          "plugin": {
            "kind": "Table",
            "spec": {
              "density": "compact",
              "transforms": [
                {
                  "kind": "MergeSeries",
                  "spec": {}
                }
              ],
              "columnSettings": [
                { "name": "timestamp", "enableSorting": true, "hide": true },
                { "name": "namespace", "enableSorting": true, "width": "auto", "header": "Namespace" },
                { "name": "value #1", "enableSorting": true, "format": { "unit": "percent-decimal", "decimalPlaces": 2 }, "sort": "asc", "header": " CPU Utilization %", "width": "auto" },
                { "name": "value #2", "header": "CPU Usage", "format": { "unit": "decimal", "decimalPlaces": 3 }, "width": 110 },
                { "name": "value #3", "header": "CPU Request", "format": { "unit": "decimal", "shortValues": true, "decimalPlaces": 3 }, "width": "auto" },
                { "name": "value #4", "header": "CPU Recommendation", "format": { "unit": "decimal", "shortValues": true, "decimalPlaces": 2 }, "width": "auto" }
              ],
              "cellSettings": [
                { "condition": { "kind": "Misc", "spec": { "value": "null" } }, "text": "N/A" }
              ]
            }
          },
          "queries": [
            {
              "kind": "TimeSeriesQuery",
              "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:cpu_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:]) / max_over_time(sum by (namespace) (acm_rs:namespace:cpu_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } }
            },
            {
              "kind": "TimeSeriesQuery",
              "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:cpu_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:]) " } } }
            },
            {
              "kind": "TimeSeriesQuery",
              "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:cpu_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } }
            },
            {
              "kind": "TimeSeriesQuery",
              "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:cpu_recommendation{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } }
            },
            {
              "kind": "TimeSeriesQuery",
              "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:cpu_request_hard{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } }
            }
          ],
          "links": []
        }
      },
      "CPUQuotaTable-1": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "Memory Quota Table" },
          "plugin": {
            "kind": "Table",
            "spec": {
              "density": "compact",
              "transforms": [ { "kind": "MergeSeries", "spec": {} } ],
              "columnSettings": [
                { "name": "timestamp", "enableSorting": true, "hide": true },
                { "name": "namespace", "enableSorting": true, "width": "auto", "header": "Namespace" },
                { "name": "value #1", "enableSorting": true, "format": { "unit": "percent-decimal", "decimalPlaces": 2 }, "sort": "asc", "header": " Memory Utilization %", "width": "auto" },
                { "name": "value #2", "header": "Memory Usage", "format": { "unit": "bytes" }, "width": 110 },
                { "name": "value #3", "header": "Memory Request", "format": { "unit": "bytes" }, "width": 110 },
                { "name": "value #4", "header": "Memory Recommendation", "format": { "unit": "bytes" }, "width": "auto" }
              ],
              "cellSettings": [ { "condition": { "kind": "Misc", "spec": { "value": "null" } }, "text": "N/A" } ]
            }
          },
          "queries": [
            { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:memory_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:]) / max_over_time(sum by (namespace) (acm_rs:namespace:memory_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } } },
            { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:memory_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } } },
            { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:memory_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } } },
            { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:memory_recommendation{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } } },
            { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (namespace) (acm_rs:namespace:memory_request_hard{cluster=\"$cluster\", profile=\"$profile\"})[$days:])" } } } }
          ],
          "links": []
        }
      },
      "CPURecommendation": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "CPU Recommendation" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "decimal" }, "sparkline": {}, "valueFontSize": 48, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:cpu_recommendation{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      },
      "CPURecommendation-1": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "CPU Usage" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "decimal" }, "sparkline": {}, "valueFontSize": 48, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:cpu_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      },
      "CPURecommendation-2": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "CPU Request" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "decimal" }, "sparkline": {}, "valueFontSize": 48, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:cpu_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      },
      "CPURecommendation-3": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "CPU Utilization" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "percent-decimal" }, "sparkline": {}, "valueFontSize": 48, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:cpu_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:]) / max_over_time(sum by (cluster)(acm_rs:cluster:cpu_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      },
      "CPURecommendation-4": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "Mem Recommendation" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "bytes", "decimalPlaces": 1 }, "sparkline": {}, "valueFontSize": 40, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:memory_recommendation{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      },
      "CPURecommendation-5": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "Mem Usage" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "bytes", "decimalPlaces": 1 }, "sparkline": {}, "valueFontSize": 40, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:memory_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      },
      "CPURecommendation-6": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "Mem Request" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "bytes", "decimalPlaces": 1 }, "sparkline": {}, "valueFontSize": 40, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:memory_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      },
      "CPURecommendation-7": {
        "kind": "Panel",
        "spec": {
          "display": { "name": "Mem Utilization" },
          "plugin": { "kind": "StatChart", "spec": { "calculation": "last-number", "format": { "unit": "percent-decimal", "decimalPlaces": 1 }, "sparkline": {}, "valueFontSize": 40, "mappings": [ { "kind": "Misc", "spec": { "value": "null", "result": { "value": "N/A" } } } ], "thresholds": { "steps": [] } } },
          "queries": [ { "kind": "TimeSeriesQuery", "spec": { "plugin": { "kind": "PrometheusTimeSeriesQuery", "spec": { "query": "max_over_time(sum by (cluster)(acm_rs:cluster:memory_usage{cluster=\"$cluster\", profile=\"$profile\"})[$days:]) / max_over_time(sum by (cluster)(acm_rs:cluster:memory_request{cluster=\"$cluster\", profile=\"$profile\"})[$days:])", "seriesNameFormat": "" } } } } ],
          "links": []
        }
      }
    },
    "layouts": [
      { "kind": "Grid", "spec": { "items": [
        { "x": 0,  "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation" } },
        { "x": 3,  "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation-1" } },
        { "x": 6,  "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation-2" } },
        { "x": 9,  "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation-3" } },
        { "x": 12, "y": 4,  "width": 12, "height": 9,  "content": { "$ref": "#/spec/panels/memTopNamespaces" } },
        { "x": 21, "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation-7" } },
        { "x": 18, "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation-6" } },
        { "x": 15, "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation-5" } },
        { "x": 12, "y": 0,  "width": 3,  "height": 4,  "content": { "$ref": "#/spec/panels/CPURecommendation-4" } },
        { "x": 0,  "y": 4,  "width": 12, "height": 9,  "content": { "$ref": "#/spec/panels/cpuTopNamespaces" } },
        { "x": 0,  "y": 13, "width": 12, "height": 6,  "content": { "$ref": "#/spec/panels/CPUQuotaTable" } },
        { "x": 12, "y": 13, "width": 12, "height": 6,  "content": { "$ref": "#/spec/panels/CPUQuotaTable-1" } }
      ] } }
    ],
    "variables": [
      { "kind": "ListVariable", "spec": { "defaultValue": "local-cluster", "allowAllValue": false, "allowMultiple": false, "plugin": { "kind": "PrometheusLabelValuesVariable", "spec": { "labelName": "cluster", "matchers": [ "acm_rs:cluster:cpu_request" ] } }, "name": "cluster" } },
      { "kind": "ListVariable", "spec": { "defaultValue": "Max OverAll", "allowAllValue": false, "allowMultiple": false, "plugin": { "kind": "PrometheusLabelValuesVariable", "spec": { "labelName": "profile", "matchers": [ "acm_rs:namespace:cpu_usage{cluster=\"$cluster\"}" ] } }, "name": "profile" } },
      { "kind": "ListVariable", "spec": { "defaultValue": "10d", "allowAllValue": false, "allowMultiple": false, "plugin": { "kind": "StaticListVariable", "spec": { "values": [ "1d", "2d", "5d", "10d", "30d", "60d", "90d" ] } }, "name": "days" } }
    ],
    "duration": "1w",
    "refreshInterval": "0s",
    "datasources": {}
  }
}`
