package proxy

import "testing"

func TestMapModel(t *testing.T) {
	cases := map[string]string{
		// Upstream defaults to provider "anthropic" for IDs without "/" and
		// then rejects non-Anthropic models, so these must resolve.
		"muse-spark-1.3-contributor":      "meta/muse-spark-1.3-contributor",
		"muse-spark-1.3":                  "meta/muse-spark-1.3-contributor",
		"meta/muse-spark-1.3-contributor": "meta/muse-spark-1.3-contributor",
		"META/MUSE-SPARK-1.3-CONTRIBUTOR": "meta/muse-spark-1.3-contributor",
		// Suffix matching must not break explicit full IDs.
		"deepseek/deepseek-v4.1-flash": "deepseek/deepseek-v4.1-flash",
		"Kimi-K2.6":                    "moonshotai/Kimi-K2.6",
		"kimi-k2.6":                    "moonshotai/Kimi-K2.6",
		// Unknown models pass through untouched.
		"totally-unknown-model": "totally-unknown-model",
	}
	for in, want := range cases {
		if got := MapModel(in); got != want {
			t.Errorf("MapModel(%q) = %q, want %q", in, got, want)
		}
	}
}
