package signup

import "testing"

func TestNormalize(t *testing.T) {
	valid := []struct {
		in   string
		want string
		kind Kind
	}{
		{"@Aziz_19", "@aziz_19", KindTelegram},
		{"  @rulda_app ", "@rulda_app", KindTelegram},
		{"90 123 45 67", "+998901234567", KindPhone},
		{"901234567", "+998901234567", KindPhone},
		{"+998 (90) 123-45-67", "+998901234567", KindPhone},
		{"998901234567", "+998901234567", KindPhone},
		{"+7 912 345 67 89", "+79123456789", KindPhone},
	}
	for _, tc := range valid {
		got, kind, err := Normalize(tc.in)
		if err != nil {
			t.Errorf("Normalize(%q): unexpected error %v", tc.in, err)
			continue
		}
		if got != tc.want || kind != tc.kind {
			t.Errorf("Normalize(%q) = %q, %q; want %q, %q", tc.in, got, kind, tc.want, tc.kind)
		}
	}

	invalid := []string{
		"",
		"abc",
		"@abc",              // too short for Telegram
		"@1abcde",           // must start with a letter
		"@abc-def",          // no hyphens
		"aziz_19",           // username without @
		"12345",             // too short for a phone
		"+9989012345678901", // more than 15 digits
		"+998 90 12a 45 67",
		"<script>",
	}
	for _, in := range invalid {
		if got, _, err := Normalize(in); err == nil {
			t.Errorf("Normalize(%q) = %q; want an error", in, got)
		}
	}
}
