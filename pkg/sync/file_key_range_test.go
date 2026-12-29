/*
 * JuiceFS, Copyright 2026 Juicedata, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package sync

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/juicedata/juicefs/pkg/object"
)

func rangeFileStore(t *testing.T, dir string) object.ObjectStorage {
	t.Helper()
	s, err := object.CreateStorage("file", dir+"/", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFileSyncKeyRange(t *testing.T) {
	src := rangeFileStore(t, t.TempDir())
	for _, k := range []string{"0", "a", "aa", "b", "c"} {
		if err := src.Put(t.Context(), k, strings.NewReader(k)); err != nil {
			t.Fatal(err)
		}
	}
	for _, threads := range []int{1, 2} {
		for _, sorted := range []bool{false, true} {
			t.Run(fmt.Sprintf("list-threads=%d/external-sort=%t", threads, sorted), func(t *testing.T) {
				dir := t.TempDir()
				cfg := &Config{Start: "a", End: "b", Threads: 1, ListThreads: threads,
					ListDepth: 1, Limit: -1, MaxSize: math.MaxInt64, Quiet: true}
				if sorted {
					cfg.ExternalSortDir = t.TempDir()
				}
				if err := Sync(t.Context(), src, rangeFileStore(t, dir), cfg); err != nil {
					t.Fatal(err)
				}
				files, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, f := range files {
					got = append(got, f.Name())
				}
				if want := []string{"a", "aa", "b"}; !slices.Equal(got, want) {
					t.Fatalf("copied %q, want %q", got, want)
				}
			})
		}
	}
}

func TestDelimiterKeyRange(t *testing.T) {
	src := rangeFileStore(t, t.TempDir())
	for _, k := range []string{"a", "d/a", "d/aa", "z"} {
		if err := src.Put(t.Context(), k, strings.NewReader(k)); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		start, end   string
		includeStart bool
		want         []string
	}{
		{"d/", "d/", true, []string{"d/"}},
		{"d/a", "d/aa", false, []string{"d/aa"}},
	} {
		ch, err := listAll(t.Context(), src, "", tc.start, tc.end, true, tc.includeStart, "")
		if err != nil {
			t.Fatal(err)
		}
		if got := collectKeys(t, ch); !slices.Equal(got, tc.want) {
			t.Errorf("start=%q end=%q includeStart=%t: got %q, want %q", tc.start, tc.end, tc.includeStart, got, tc.want)
		}
	}
}
