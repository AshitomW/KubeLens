package metrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPrometheusProvider_TimeSeriesAndUnavailable(t *testing.T) {
	p := NewPrometheusProvider("")
	_, _, st := p.TimeSeries(context.Background(), "default", time.Hour)
	if st.Available {
		t.Fatal("expected unavailable when URL is empty")
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"matrix","result":[{"values":[[1700000000,"125.5"],[1700000060,"140.0"]]}]}}`))
	}))
	defer ts.Close()

	p = NewPrometheusProvider(ts.URL)
	cpu, mem, st := p.TimeSeries(context.Background(), "production", time.Hour)
	if !st.Available || cpu == nil || mem == nil {
		t.Fatalf("expected available series, got status=%+v", st)
	}
	if len(cpu.Points) != 2 || *cpu.Current != 140.0 {
		t.Fatalf("unexpected CPU series: %+v", cpu)
	}
}

