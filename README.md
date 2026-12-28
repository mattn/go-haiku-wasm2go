# go-haiku-wasm2go

古池や蛙飛び込む水の音

[go-haiku](https://github.com/mattn/go-haiku) with
[go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go) instead of
kagome. Pure Go, and needs less memory with a large dictionary.

## Usage

```go
import haiku "github.com/mattn/go-haiku-wasm2go"
```

```go
dict, err := haiku.NewDict(map[string]string{"dicdir": "/path/to/dic"})
if err != nil {
	log.Fatal(err)
}
defer dict.Close()

if haiku.MatchWithOpt(text, []int{5, 7, 5}, &haiku.Opt{Dict: dict}) {
	log.Println(text + " is haiku")
}
```

Load the dictionary once. It can be used by multiple goroutines, which take
turns.

`UseDict` sets the dictionary for `Match` and `Find`.

## Dictionary

It is a compiled dictionary for MeCab in UTF-8: the IPA dictionary, NEologd or
UniDic 2.1.2. go-haiku is made for the words of UniDic, and with the IPA
dictionary alone some haiku are missed.

`NewDictFS` reads it from an `fs.FS`.

## Differences from go-haiku

- `Opt.Dict` is a `*haiku.Dict`.
- There is no `Opt.UserDict`. Compile the user dictionary with
  `mecab-dict-index -u`, and pass it as `"userdic"`. Its features can be the
  three of kagome: part of speech, words, reading.

```
せい,1288,1288,4000,カスタム名詞,せい,セイ
```

## Test

```
$ HAIKU_DICDIR=/path/to/unidic go test ./...
```

## License

MIT

## Author

Yasuhiro Matsumoto (a.k.a mattn)
