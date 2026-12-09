package protocol

import (
	"encoding/json"
	"testing"
)

func TestReadyGateJSONRoundTripAndCompat(t *testing.T) {
	in := State{
		Video:         "aaaaaaaaaaa",
		TrackSequence: 3,
		ReadyGate:     true,
		Gate:          &Gate{Ready: 2, Total: 3, ExpiresIn: 8.5},
		Revision:      5,
	}
	data, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal state: %v", err)
	}
	var out State
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal state: %v", err)
	}
	if !out.ReadyGate || out.Gate == nil || out.Gate.Ready != 2 || out.Gate.Total != 3 || out.Gate.ExpiresIn != 8.5 {
		t.Fatalf("unexpected gate round-trip: %+v", out)
	}

	// Legacy JSON without gate fields decodes with nil Gate and ReadyGate=false.
	var legacy State
	if err := json.Unmarshal([]byte(`{"video":"aaaaaaaaaaa","revision":1,"unknown_future_field":123}`), &legacy); err != nil {
		t.Fatalf("unmarshal legacy state: %v", err)
	}
	if legacy.ReadyGate || legacy.Gate != nil || legacy.Video != "aaaaaaaaaaa" {
		t.Fatalf("unexpected legacy state: %+v", legacy)
	}

	cmdBytes, err := json.Marshal(Command{Action: "ready", Sequence: 4})
	if err != nil {
		t.Fatalf("marshal command: %v", err)
	}
	var cmd Command
	if err := json.Unmarshal(cmdBytes, &cmd); err != nil {
		t.Fatalf("unmarshal command: %v", err)
	}
	if cmd.Action != "ready" || cmd.Sequence != 4 {
		t.Fatalf("unexpected command round-trip: %+v", cmd)
	}
}
