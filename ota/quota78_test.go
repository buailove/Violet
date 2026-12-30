package main

import "testing"

func TestQuota78(t *testing.T) {
	for _, s := range []string{"", "", "123|手机号|1|11|9|1", "0|3 GB|1|123|9|1", "1|3 GB|2|111|30|1", "33|4 GB|99|111|8|1", "0||1|5555555|9|2"} {
		if parse78(s, 700000) != nil {
			t.Fatal(s)
		}
	}
	if q := parse78("0||1|1|9|1", 700000); q == nil || q.State != 5 {
		t.Fatal(q)
	}
	if q := parse78("500|0.50 GB|2|499|-1|2", 700000); q == nil || q.Value != "0.50 GB" || q.Slot != 2 {
		t.Fatal(q)
	}
}
