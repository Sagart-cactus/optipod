package metrics

import (
	"context"
	"fmt"

	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"golang.org/x/sync/errgroup"
)

// Keep configuration order for deterministic tie breaks. Every scraper must
// answer successfully before a partial result can influence a recommendation.
func readReplicas[T any](ctx context.Context, clients []v1.API, read func(context.Context, v1.API) (T, error)) ([]T, error) {
	if len(clients) == 1 {
		v, err := read(ctx, clients[0])
		return []T{v}, err
	}
	g, ctx := errgroup.WithContext(ctx)
	out := make([]T, len(clients))
	for i, c := range clients {
		g.Go(func() error {
			value, err := read(ctx, c)
			if err != nil {
				return fmt.Errorf("prometheus replica %d: %w", i+1, err)
			}
			out[i] = value
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}

// All scrapers evaluate the same grid. The existing range readers retain one
// observation per timestamp, including an observed peak from either scraper.
func (p *PrometheusProvider) queryRange(ctx context.Context, q string, r v1.Range) (model.Value, v1.Warnings, error) {
	if len(p.clients) == 1 {
		return queryGrid(ctx, p.clients[0], q, r)
	}
	results, err := readReplicas(ctx, p.clients, func(ctx context.Context, c v1.API) (model.Matrix, error) {
		v, w, err := queryGrid(ctx, c, q, r)
		if err != nil {
			return nil, err
		}
		if len(w) > 0 {
			return nil, fmt.Errorf("incomplete Prometheus result: %v", w)
		}
		m, ok := v.(model.Matrix)
		if !ok {
			return nil, fmt.Errorf("unexpected result type: %T", v)
		}
		return m, nil
	})
	if err != nil {
		return nil, nil, err
	}
	var m model.Matrix
	for _, part := range results {
		m = append(m, part...)
	}
	return m, nil, nil
}

// Prometheus limits each range query to 11,000 points per series. Preserve
// the evaluation phase across inclusive pages. Consumers merge by timestamp
// and reject partial results, including a warning on any individual page.
func queryGrid(ctx context.Context, client v1.API, query string, grid v1.Range) (model.Value, v1.Warnings, error) {
	const maxSteps = 10000
	if grid.Step <= 0 {
		return nil, nil, fmt.Errorf("invalid query step %s", grid.Step)
	}
	if grid.End.Sub(grid.Start)/grid.Step <= maxSteps {
		v, w, _, err := client.QueryRange(ctx, query, grid)
		return v, w, err
	}
	var result model.Matrix
	for !grid.Start.After(grid.End) {
		page := grid
		if page.End.Sub(page.Start)/grid.Step > maxSteps {
			page.End = page.Start.Add(maxSteps * grid.Step)
		}
		v, w, _, err := client.QueryRange(ctx, query, page)
		if err != nil || len(w) > 0 {
			return nil, w, err
		}
		matrix, ok := v.(model.Matrix)
		if !ok {
			return nil, nil, fmt.Errorf("unexpected result type: %T", v)
		}
		result = append(result, matrix...)
		grid.Start = page.End.Add(grid.Step)
	}
	return result, nil, nil
}
