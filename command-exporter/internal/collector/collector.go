package collector

import (
	"context"
	"log/slog"
	"sync"

	"command-exporter/internal/config"
	"command-exporter/internal/executor"

	"github.com/prometheus/client_golang/prometheus"
)

type CommandCollector struct {
	profiles []config.ProfileConfig
}

func NewCommandCollector(profiles []config.ProfileConfig) *CommandCollector {
	return &CommandCollector{
		profiles: profiles,
	}
}

func (c *CommandCollector) Describe(ch chan<- *prometheus.Desc) {
	// Dejar este método vacío convierte a este Collector en un "Unchecked Collector".
	// Esto es necesario para permitir que la configuración dinámica del YAML
	// exponga métricas sin que Prometheus valide exhaustivamente los descriptores en MustRegister,
	// lo cual causaría un 'panic' si se usan nombres de métrica duplicados con diferentes labels.
}

func (c *CommandCollector) Collect(ch chan<- prometheus.Metric) {
	var wg sync.WaitGroup
	ctx := context.Background()

	for _, p := range c.profiles {
		wg.Add(1)
		go func(profile config.ProfileConfig) {
			defer wg.Done()

			result := executor.ExecuteProfile(ctx, profile)
			if result.Error != nil {
				slog.Error("Failed to execute command", "profile", profile.Name, "error", result.Error)
				// Si el comando falla, NO enviamos la métrica.
				// Es mejor que Prometheus reporte "absent" (ausente) a que reporte un 0 falso,
				// lo que podría ocultar caídas del sistema en los dashboards.
				return
			}

			desc := prometheus.NewDesc(
				profile.MetricName,
				profile.Description,
				nil,
				profile.Labels,
			)

			metric, err := prometheus.NewConstMetric(
				desc,
				prometheus.GaugeValue,
				result.Value,
			)

			if err != nil {
				slog.Error("Failed to create metric", "profile", profile.Name, "error", err)
				return
			}

			ch <- metric
		}(p)
	}

	wg.Wait()
}
