package haiku

import (
	"bufio"
	"log"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

var testDict *Dict

// testDic returns the dictionary of HAIKU_DICDIR: UniDic 2.1.2 or NEologd,
// as the test data needs them.
func testDic(t *testing.T) *Dict {
	t.Helper()
	dir := os.Getenv("HAIKU_DICDIR")
	if dir == "" {
		t.Skip("HAIKU_DICDIR is not set")
	}
	if testDict == nil {
		d, err := NewDict(map[string]string{"dicdir": dir})
		if err != nil {
			t.Fatal(err)
		}
		testDict = d
	}
	return testDict
}

func testMatch(t *testing.T, filename string, rules []int, judge bool) {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	opts := &Opt{
		Dict:  testDic(t),
		Debug: testing.Verbose(),
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		text := scanner.Text()
		if strings.HasPrefix(text, "#") {
			continue
		}
		t.Logf("%s (%v:%v)", text, filename, judge)
		if MatchWithOpt(text, rules, opts) != judge {
			t.Errorf("%q for %q must be %v", text, filename, rules)
		}
	}
}

func TestHaiku(t *testing.T) {
	testMatch(t, "testdata/haiku.good", []int{5, 7, 5}, true)
	testMatch(t, "testdata/haiku.bad", []int{5, 7, 5}, false)
	testMatch(t, "testdata/tanka.good", []int{5, 7, 5, 7, 7}, true)
	testMatch(t, "testdata/tanka.bad", []int{5, 7, 5, 7, 7}, false)
}

func TestFindKatakanaTerminates(t *testing.T) {
	opts := &Opt{Dict: testDic(t)}
	for _, text := range []string{
		"テスト",
		"テストです",
		"カレーライスを食べる",
		"古池やテスト飛び込むテストの音",
	} {
		done := make(chan struct{})
		go func() {
			defer close(done)
			if _, err := FindWithOpt(text, []int{5, 7, 5}, opts); err != nil {
				t.Error(err)
			}
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("FindWithOpt(%q) did not return", text)
		}
	}
}

// Spaces and line breaks must be words, or MeCab analyzes the text as if there
// was nothing between the lines.
func TestSpaces(t *testing.T) {
	d := testDic(t)
	for _, sep := range []string{"\n", " ", "　", "\r\n \n"} {
		morphs, err := d.analyze("春の海" + sep + "ひねもすのたり")
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, m := range morphs {
			if m.surface == "　" && isIgnore(d, m.features) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%q: %d spaces in %q", sep, n, morphs)
		}
	}
}

func TestConcurrent(t *testing.T) {
	opts := &Opt{Dict: testDic(t)}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				if !MatchWithOpt("いつもより、電車すいてる、しごおさめ", []int{5, 7, 5}, opts) {
					t.Error("does not match")
				}
			}
		}()
	}
	wg.Wait()
}

func TestNewDictError(t *testing.T) {
	if d, err := NewDict(map[string]string{"dicdir": t.TempDir()}); err == nil {
		d.Close()
		t.Error("no error")
	}
}

// MeCab puts symbols in a row into one word, together with the space that
// replaces the punctuation between them.
func TestSymbolsAroundSpace(t *testing.T) {
	opts := &Opt{Dict: testDic(t)}
	const haiku = "古池や蛙飛び込む水の音"
	if !MatchWithOpt(haiku, []int{5, 7, 5}, opts) {
		t.Fatalf("%q must match", haiku)
	}
	for _, s := range []string{"(！？)", "（！）", "(笑いなし)", "🎵 🎵", "( )"} {
		want := s != "(笑いなし)"
		if got := MatchWithOpt(haiku+s, []int{5, 7, 5}, opts); got != want {
			t.Errorf("%q: got %v, want %v", haiku+s, got, want)
		}
	}
}

// Not every dictionary makes such a word: ipadic does, UniDic does not.
func TestSymbolsWithSpace(t *testing.T) {
	for s, want := range map[string]bool{"(　)": true, "🎵　🎵": true, "(": true, "(a　)": false} {
		if got := reSymbols.MatchString(s); got != want {
			t.Errorf("%q: got %v, want %v", s, got, want)
		}
	}
}

// 並立助詞 connects the word before it: 章太郎|と英子の is not a phrase break.
// UniDic calls it 格助詞, so the rule is tested by itself.
func TestParticleLeading(t *testing.T) {
	for _, kind := range []string{"並立助詞", "格助詞", "係助詞", "接続助詞", "連体化"} {
		if isWord(nil, []string{"助詞", kind}) {
			t.Errorf("%s must not lead a phrase", kind)
		}
	}
}
