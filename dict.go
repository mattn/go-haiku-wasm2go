package haiku

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"github.com/mattn/go-mecab-wasm2go"
)

// Dict is a dictionary of MeCab. It is safe for concurrent use.
type Dict struct {
	tagger mecab.MeCab

	// columns of the features, or -1
	inflectionalForm int
	pronunciation    int
}

// NewDict loads a dictionary for MeCab in UTF-8: the IPA dictionary, NEologd
// or UniDic. args are the options of the mecab command, such as "dicdir" and
// "userdic". Without "dicdir" it loads the dictionary mecabrc names.
//
// The features of the words in a user dictionary are either the same as those
// of the dictionary, or these three: part of speech, words, reading.
func NewDict(args map[string]string) (*Dict, error) {
	return newDict(mecab.New(args))
}

// NewDictFS is like [NewDict] but reads the dictionary from fsys. "dicdir" is
// a directory in fsys, and its root by default.
func NewDictFS(fsys fs.FS, args map[string]string) (*Dict, error) {
	return newDict(mecab.NewFS(fsys, args))
}

func newDict(tagger mecab.MeCab, err error) (*Dict, error) {
	if err != nil {
		return nil, err
	}
	d := &Dict{tagger: tagger}
	// Tell the dictionary by the features of a word that all of them have.
	morphs, err := d.analyze("水")
	if err != nil {
		tagger.Destroy()
		return nil, err
	}
	n := 0
	if len(morphs) == 1 && morphs[0].features[0] == "名詞" {
		n = len(morphs[0].features)
	}
	switch {
	case n == 9: // IPA dictionary
		d.inflectionalForm, d.pronunciation = 5, 8
	case n >= 12: // UniDic
		d.inflectionalForm, d.pronunciation = 5, 9
	default:
		tagger.Destroy()
		return nil, fmt.Errorf("haiku: not a dictionary in UTF-8 of a known format")
	}
	return d, nil
}

// Close frees the dictionary.
func (d *Dict) Close() {
	d.tagger.Destroy()
}

type morph struct {
	surface  string
	features []string
}

var reSpaces = regexp.MustCompile(`[\s　]+`)

// analyze splits text into words. MeCab skips spaces and line breaks, and
// analyzes what is before and after them as if they were not there. A
// full-width space is a word in the dictionaries, and so keeps them apart.
func (d *Dict) analyze(text string) ([]morph, error) {
	text = reSpaces.ReplaceAllString(text, "　")
	// A lattice of its own: the nodes of the tagger are gone when it parses
	// again, maybe in another goroutine.
	lattice, err := mecab.NewLattice()
	if err != nil {
		return nil, err
	}
	defer lattice.Destroy()
	lattice.SetSentence(text)
	if err := d.tagger.ParseLattice(lattice); err != nil {
		return nil, err
	}
	var morphs []morph
	for node := lattice.BOSNode().Next(); node.Stat() != mecab.EOSNode; node = node.Next() {
		features, err := splitFeatures(node.Feature())
		if err != nil {
			return nil, err
		}
		morphs = append(morphs, morph{surface: node.Surface(), features: features})
	}
	return morphs, nil
}

func splitFeatures(s string) ([]string, error) {
	if !strings.Contains(s, `"`) {
		return strings.Split(s, ","), nil
	}
	return csv.NewReader(strings.NewReader(s)).Read()
}
