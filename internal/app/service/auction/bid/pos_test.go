package bid

import "testing"

func TestPosOK(t *testing.T) {
	if !PosOK(nil, 0, true) || !PosOK(nil, 4, false) || !PosOK([]int32{1, 4}, 0, false) || !PosOK([]int32{1, 4}, 4, true) || !PosOK([]int32{0, 1}, 0, true) {
		t.Fatal("expected match")
	}
	if PosOK(nil, 1, true) || PosOK([]int32{1, 4}, 7, true) || PosOK([]int32{1, 4}, 0, true) {
		t.Fatal("position is not selected")
	}
	if ExplainPos([]int32{1}, 3, true) == "" {
		t.Fatal("expected reason")
	}
}
