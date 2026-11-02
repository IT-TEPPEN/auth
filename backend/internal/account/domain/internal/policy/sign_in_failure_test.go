package policy

import "testing"

func TestJudgeFailures(t *testing.T) {
	const ok, ng = true, false
	cases := []struct {
		name   string
		recent []bool // newest first
		want   FailureVerdict
	}{
		{"2 回目の失敗", []bool{ng, ng, ok}, FailureVerdict{}},
		{"初めての 3 回連続", []bool{ng, ng, ng}, FailureVerdict{Warn: true}},
		{"成功の後の 3 回連続", []bool{ng, ng, ng, ok, ng}, FailureVerdict{Warn: true}},
		{"4 回連続では警告しない", []bool{ng, ng, ng, ng, ok}, FailureVerdict{}},
		{"5 回連続でロック", []bool{ng, ng, ng, ng, ng}, FailureVerdict{Lock: true}},
		{"失敗と成功の繰り返し", []bool{ng, ok, ng, ok, ng}, FailureVerdict{}},
	}
	for _, c := range cases {
		if got := JudgeFailures(c.recent); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}
