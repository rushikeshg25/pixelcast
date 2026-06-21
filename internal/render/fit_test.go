package render

import "testing"

func TestCanvas(t *testing.T) {
	w, h := Canvas(80, 24)
	if w != 80 || h != 48 {
		t.Fatalf("Canvas(80,24) = %d,%d; want 80,48", w, h)
	}
}

func TestFitPreservesAspectAndEvenHeight(t *testing.T) {
	tests := []struct {
		name                   string
		srcW, srcH, pxW, pxH   int
		wantW, wantH           int
	}{
		{"wide image limited by width", 200, 100, 80, 200, 80, 40},
		{"tall image limited by height", 100, 400, 200, 80, 20, 80},
		{"square into square canvas", 50, 50, 40, 40, 40, 40},
		{"odd height rounded down", 3, 5, 100, 9, 5, 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h := Fit(tt.srcW, tt.srcH, tt.pxW, tt.pxH)
			if w != tt.wantW || h != tt.wantH {
				t.Errorf("Fit(%d,%d,%d,%d) = %d,%d; want %d,%d",
					tt.srcW, tt.srcH, tt.pxW, tt.pxH, w, h, tt.wantW, tt.wantH)
			}
			if h%2 != 0 {
				t.Errorf("height %d is not even", h)
			}
		})
	}
}

func TestFitZeroInputs(t *testing.T) {
	if w, h := Fit(0, 10, 10, 10); w != 0 || h != 0 {
		t.Errorf("Fit with zero src width = %d,%d; want 0,0", w, h)
	}
}
