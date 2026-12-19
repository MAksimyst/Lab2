package dataset

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func fixed() Dataset {
	seed := int64(0)
	return Dataset{
		Subject:     "USD",
		Generator:   "test",
		RetrievedAt: time.Date(2026, 12, 18, 12, 0, 0, 0, time.FixedZone("", 2*3600)),
		Seed:        &seed,
		Values:      []float64{30, 25.5, 30, 25.5, 40},
	}
}

func TestRoundTrip(t *testing.T) {
	want := fixed()
	raw, err := Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Read(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Values, want.Values) {
		t.Errorf("значення/порядок/повтори: %v != %v", got.Values, want.Values)
	}
	if got.Seed == nil || *got.Seed != 0 {
		t.Errorf("seed 0 має зберегтися, отримали %v", got.Seed)
	}
	if !got.RetrievedAt.Equal(want.RetrievedAt) || got.Subject != "USD" || got.Generator != "test" {
		t.Errorf("метадані не збереглися: %+v", got)
	}
}

func TestNoSeedIsOmitted(t *testing.T) {
	d := fixed()
	d.Seed = nil
	raw, err := Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"seed"`) {
		t.Error("seed не мав потрапити в JSON")
	}
	got, err := Unmarshal(raw)
	if err != nil || got.Seed != nil {
		t.Errorf("очікували seed=nil, err=%v seed=%v", err, got.Seed)
	}
}

func TestCountBounds(t *testing.T) {
	for _, n := range []int{5, 100} {
		d := fixed()
		d.Values = make([]float64, n)
		for i := range d.Values {
			d.Values[i] = 30
		}
		raw, err := Marshal(d)
		if err != nil {
			t.Fatalf("%d значень мають прийматися: %v", n, err)
		}
		if _, err := Unmarshal(raw); err != nil {
			t.Fatalf("%d значень мають читатися: %v", n, err)
		}
	}
	for _, n := range []int{4, 101} {
		d := fixed()
		d.Values = make([]float64, n)
		for i := range d.Values {
			d.Values[i] = 30
		}
		if _, err := Marshal(d); err == nil {
			t.Errorf("%d значень мають відхилятися", n)
		}
	}
}

func TestInvalidJSON(t *testing.T) {
	raw, err := Marshal(fixed())
	if err != nil {
		t.Fatal(err)
	}
	valid := string(raw)
	replace := func(old, new string) string {
		if !strings.Contains(valid, old) {
			t.Fatalf("у фікстурі немає %q", old)
		}
		return strings.Replace(valid, old, new, 1)
	}

	cases := map[string]string{
		"порожній файл":            "",
		"зламаний JSON":            "{",
		"null":                     "null",
		"зайве поле":               replace(`"subject"`, `"extra": 1, "subject"`),
		"другий документ":          valid + " {}",
		"сторонній текст":          valid + " текст",
		"схема":                    replace(`"schemaVersion": 1`, `"schemaVersion": 2`),
		"чужий варіант":            replace(`"variant": 13`, `"variant": 5`),
		"одиниця":                  replace(`"unit": "UAH"`, `"unit": "USD"`),
		"поганий час":              replace(`2026-12-18T12:00:00+02:00`, `учора`),
		"час без пояса":            replace(`2026-12-18T12:00:00+02:00`, `2026-12-18T12:00:00`),
		"порожній предмет":         replace(`"subject": "USD"`, `"subject": " "`),
		"не той тип":               replace(`"subject": "USD"`, `"subject": 5`),
		"немає values":             replace(`"values"`, `"vals"`),
		"count не збігається":      replace(`"count": 5`, `"count": 6`),
		"значення поза діапазоном": replace(`40`, `80.01`),
		"значення-рядок":           replace(`40`, `"40"`),
		"замало значень":           `{"schemaVersion":1,"variant":13,"unit":"UAH","subject":"USD","generator":"g","retrievedAt":"2026-12-18T12:00:00Z","values":[30,30,30,30]}`,
		"забагато значень":         `{"schemaVersion":1,"variant":13,"unit":"UAH","subject":"USD","generator":"g","retrievedAt":"2026-12-18T12:00:00Z","values":[` + strings.Repeat("30,", 100) + `30]}`,
		"понад 1 MiB":              strings.Repeat(" ", MaxInputBytes+1),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Read(strings.NewReader(input)); err == nil {
				t.Fatal("некоректні дані прийнято")
			}
		})
	}
}

func TestTrailingWhitespaceAllowed(t *testing.T) {
	raw, _ := Marshal(fixed())
	if _, err := Unmarshal(append(raw, " \n\t\n"...)); err != nil {
		t.Fatal(err)
	}
}

func TestWriteNewDoesNotOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.json")
	if err := WriteNew(path, []byte("перший")); err != nil {
		t.Fatal(err)
	}
	if err := WriteNew(path, []byte("другий")); err == nil {
		t.Fatal("перезапис дозволено")
	}
	got, _ := os.ReadFile(path)
	if string(got) != "перший" {
		t.Fatalf("файл змінено: %q", got)
	}
}

func TestWriteNewMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "немає", "a.json")
	if err := WriteNew(path, []byte("x")); err == nil {
		t.Fatal("очікували помилку")
	}
}
