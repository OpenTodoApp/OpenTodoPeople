package day

import "testing"

func TestNextComesRound(t *testing.T) {
	for _, c := range []struct {
		m, d        int
		today, want string
	}{
		{12, 27, "2026-12-27", "2026-12-27"},
		{12, 26, "2026-12-27", "2027-12-26"},
		{2, 29, "2026-12-27", "2027-02-28"},
		{2, 29, "2028-02-28", "2028-02-29"},
		{2, 29, "2027-03-01", "2028-02-29"},
	} {
		if got := Next(c.m, c.d, c.today); got != c.want {
			t.Errorf("Next(%d, %d, %s) = %s, want %s", c.m, c.d, c.today, got, c.want)
		}
	}
}

func TestPartial(t *testing.T) {
	for s, want := range map[string]bool{"2019": true, "2019-06": true, "2019-06-30": true, "2019-13": false, "2019-02-30": false, "19": false, "": false, "soon": false} {
		if Partial(s) != want {
			t.Errorf("Partial(%q) = %v", s, !want)
		}
	}
	if !Exists(0, 2, 29) || Exists(2026, 2, 29) || Exists(0, 4, 31) || Exists(0, 0, 1) {
		t.Error("Exists")
	}
	if Between("2026-12-27", "2027-01-01") != 5 || Add("2026-12-27", -30) != "2026-11-27" || Year("2019-06") != 2019 {
		t.Error("reckoning")
	}
}
