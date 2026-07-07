package service

import "testing"

func TestMonitorAgentStatusMeta(t *testing.T) {
	tests := []struct {
		input    string
		status   string
		label    string
	}{
		{"", ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline},
		{"IDLE", ticketMonitorStatusOnline, ticketMonitorStatusLabelOnline},
		{"idle", ticketMonitorStatusOnline, ticketMonitorStatusLabelOnline},
		{"空闲", ticketMonitorStatusOnline, ticketMonitorStatusLabelOnline},
		{"BUSY", ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy},
		{"PAUSE", ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy},
		{"WRAPUP", ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy},
		{"置忙", ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy},
		{"呼入通话", ticketMonitorStatusBusy, ticketMonitorStatusLabelBusy},
		{"OFFLINE", ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline},
		{"离线", ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline},
		{"未知状态", ticketMonitorStatusOffline, ticketMonitorStatusLabelOffline},
	}

	for _, tt := range tests {
		status, label := monitorAgentStatusMeta(tt.input)
		if status != tt.status || label != tt.label {
			t.Fatalf("monitorAgentStatusMeta(%q) = (%q, %q), want (%q, %q)", tt.input, status, label, tt.status, tt.label)
		}
	}
}

func TestNormalizeMonitorCno(t *testing.T) {
	tests := map[string]string{
		"0049":   "0049",
		"49":     "0049",
		"12345":  "12345",
		"012345": "12345",
	}

	for input, want := range tests {
		if got := normalizeMonitorCno(input); got != want {
			t.Fatalf("normalizeMonitorCno(%q) = %q, want %q", input, got, want)
		}
	}
}
