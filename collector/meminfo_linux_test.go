// Copyright 2015 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build !nomeminfo

package collector

import (
	"io"
	"log/slog"
	"testing"

	"github.com/prometheus/procfs"
)

func TestMemInfo(t *testing.T) {
	*procPath = "fixtures/proc"
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	collector, err := NewMeminfoCollector(logger)
	if err != nil {
		panic(err)
	}

	memInfo, err := collector.(*meminfoCollector).getMemInfo()
	if err != nil {
		panic(err)
	}

	if want, got := 3831959552.0, memInfo["MemTotal_bytes"]; want != got {
		t.Errorf("want memory total %f, got %f", want, got)
	}

	if want, got := 3787456512.0, memInfo["DirectMap2M_bytes"]; want != got {
		t.Errorf("want memory directMap2M %f, got %f", want, got)
	}
}

func TestMemInfoAdditionalFields(t *testing.T) {
	for _, path := range []string{"fixtures/proc", "fixtures/meminfo/extended"} {
		t.Run(path, func(t *testing.T) {
			fs, err := procfs.NewFS(path)
			if err != nil {
				t.Fatal(err)
			}
			collector := meminfoCollector{fs: fs}
			memInfo, err := collector.getMemInfo()
			if err != nil {
				t.Fatal(err)
			}
			for name, want := range map[string]float64{
				"FileHugePages_bytes": 2048 * 1024,
				"Hugetlb_bytes":       0,
				"SecPageTables_bytes": 128 * 1024,
			} {
				got, exists := memInfo[name]
				if path == "fixtures/proc" {
					if exists {
						t.Errorf("unexpected metric %s for absent meminfo field", name)
					}
					continue
				}
				if !exists || got != want {
					t.Errorf("%s: want %f, got %f (present: %t)", name, want, got, exists)
				}
			}
		})
	}
}
