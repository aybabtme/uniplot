package barchart

import (
	"bytes"
	"strings"
	"testing"
)

func TestFprintSinglePoint(t *testing.T) {
	plot := BarChartXYs([][2]int{{19, 385}})
	var out bytes.Buffer
	if err := Fprint(&out, plot, Linear(10)); err != nil {
		t.Fatal(err)
	}
	fields := strings.Fields(out.String())
	if len(fields) != 3 || fields[0] != "19" || fields[2] != "385" {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestScaleXYsSingleBucket(t *testing.T) {
	plot := BarChartXYs([][2]int{{19, 385}, {20, 531}})
	buckets := plot.ScaleXYs(1, Linear(10))
	if len(buckets) != 1 || buckets[0].X != 19 || buckets[0].Y == nil || *buckets[0].Y != 916 {
		t.Fatalf("unexpected buckets: %+v", buckets)
	}
}

func TestScaleXYsRepeatedX(t *testing.T) {
	plot := BarChartXYs([][2]int{{19, 385}, {19, 531}})
	buckets := plot.ScaleXYs(3, Linear(10))
	if len(buckets) != 3 || buckets[0].Y == nil || *buckets[0].Y != 916 || buckets[1].Y != nil || buckets[2].Y != nil {
		t.Fatalf("unexpected buckets: %+v", buckets)
	}
}
