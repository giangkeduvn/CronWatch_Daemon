package health

import "testing"

func TestCheck(t *testing.T) {
	st := Check("CronWatch_Daemon")
	if !st.Healthy {
		t.Fatal("expected healthy status")
	}
}
