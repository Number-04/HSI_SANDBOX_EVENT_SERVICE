package helpers

import "time"

// getLocalOrIndonesiaTimezone
// Jika time.Local masih UTC (default) maka fallback ke Asia/Jakarta.
func getLocalOrIndonesiaTimezone() *time.Location {
	// Cek apakah time.Local masih UTC
	if time.Local.String() == "UTC" {
		loc, err := time.LoadLocation("Asia/Jakarta")
		if err == nil {
			return loc
		}
	}
	// Jika Local sudah sesuai, gunakan Local
	return time.Local
}

// ParseDateAutoRegion parse tanggal lalu apply timezone lokal
// atau fallback ke Indonesia jika lokal = UTC
func ParseDateAutoRegion(dateStr string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return t, err
	}

	loc := getLocalOrIndonesiaTimezone()

	return time.Date(
		t.Year(),
		t.Month(),
		t.Day(),
		0, 0, 0, 0,
		loc,
	), nil
}

// ParseDateTimeAutoRegion parse datetime lalu apply timezone lokal
// atau fallback ke Indonesia jika lokal = UTC
func ParseDateTimeAutoRegion(dateTimeStr string) (time.Time, error) {
	t, err := time.Parse("2006-01-02 15:04", dateTimeStr)
	if err != nil {
		return t, err
	}

	loc := getLocalOrIndonesiaTimezone()

	return time.Date(
		t.Year(),
		t.Month(),
		t.Day(),
		t.Hour(),
		t.Minute(),
		t.Second(),
		t.Nanosecond(),
		loc,
	), nil
}
