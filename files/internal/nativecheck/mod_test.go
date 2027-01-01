//go:build (nativecheck || nativegolden) && (linux || darwin || windows)

package nativecheck

// 0c-ime-mod：改裝功能的 C 引擎測試。測試驅動程式依環境變數 ZC_MOD_TEST 開啟改裝選項
// （toggle：切換中英時結束組字；upper：Shift＋大寫不併入混打），見 core/native/mod.c。

import (
	"slices"
	"testing"

	"github.com/0c-biggo/0c-ime/core/english"
	"github.com/0c-biggo/0c-ime/core/lexicon"
	"github.com/0c-biggo/0c-ime/core/lm"
	"github.com/0c-biggo/0c-ime/core/proto"
	"github.com/0c-biggo/0c-ime/core/zhuyin"
	"github.com/0c-biggo/0c-ime/internal/sessiontest"
)

type modWord struct {
	w, r string
	p    float64
}

func modData(t *testing.T, list []modWord, words ...string) string {
	t.Helper()
	lex, sys := lexicon.NewMem(), lm.NewMem()
	for _, e := range list {
		lex.Add(lexicon.Entry{Surface: e.w, Reading: zhuyin.ParseReading(e.r), PRW: 1})
		sys.SetUni(e.w, e.p)
	}
	var dict []english.Word
	for _, w := range words {
		dict = append(dict, english.Word{Text: w, Weight: 65})
	}
	return mixedData(t, lex, sys, dict)
}

var modDigitWords = []modWord{
	{"至", "ㄓˋ", 8e-4}, {"制", "ㄓˋ", 7e-4}, {"治", "ㄓˋ", 6e-4}, {"置", "ㄓˋ", 5e-4},
	{"質", "ㄓˋ", 4e-4}, {"致", "ㄓˋ", 3e-4}, {"製", "ㄓˋ", 2e-4},
	{"作", "ㄗㄨㄛˋ", 1e-3}, {"製作", "ㄓˋ ㄗㄨㄛˋ", 5e-4}, {"制作", "ㄓˋ ㄗㄨㄛˋ", 1e-4},
	{"只", "ㄓˇ", 1e-3}, {"能", "ㄋㄥˊ", 1e-3}, {"只能", "ㄓˇ ㄋㄥˊ", 5e-4},
	{"直", "ㄓˊ", 5e-4}, {"接", "ㄐㄧㄝ", 4e-4}, {"直接", "ㄓˊ ㄐㄧㄝ", 5e-4},
	{"按", "ㄢˋ", 4e-4}, {"鈕", "ㄋㄧㄡˇ", 2e-4}, {"按鈕", "ㄢˋ ㄋㄧㄡˇ", 3e-4},
	{"版", "ㄅㄢˇ", 3e-4}, {"半", "ㄅㄢˋ", 4e-4}, {"製版", "ㄓˋ ㄅㄢˇ", 1e-4},
	{"而", "ㄦˊ", 5e-4}, {"且", "ㄑㄧㄝˇ", 5e-4}, {"而且", "ㄦˊ ㄑㄧㄝˇ", 5e-4},
	{"偶", "ㄡˇ", 1e-4}, {"爾", "ㄦˇ", 1e-4}, {"偶爾", "ㄡˇ ㄦˇ", 2e-4},
	{"之", "ㄓ", 1e-3}, {"前", "ㄑㄧㄢˊ", 8e-4}, {"之前", "ㄓ ㄑㄧㄢˊ", 6e-4},
	{"安", "ㄢ", 3e-4}, {"裝", "ㄓㄨㄤ", 3e-4}, {"安裝", "ㄢ ㄓㄨㄤ", 4e-4},
	{"的", "ㄉㄜ˙", 1.6e-2}, {"了", "ㄌㄜ˙", 5e-3}, {"是", "ㄕˋ", 5e-3}, {"你", "ㄋㄧˇ", 2e-3},
	{"好", "ㄏㄠˇ", 1e-3}, {"治好", "ㄓˋ ㄏㄠˇ", 1e-4}, {"打", "ㄉㄚˇ", 8e-4},
	{"啊", "ㄚ˙", 8e-4}, {"阿", "ㄚˋ", 2e-4}, {"嗄", "ㄚˊ", 3e-7}, {"俺", "ㄢˇ", 1e-4},
	{"挱", "ㄙㄚ˙", 3e-8}, {"震", "ㄓㄣˋ", 5e-5},
}

var modUpperWords = []modWord{
	{"喔", "ㄛ", 1e-3}, {"噢", "ㄛ", 2e-4}, {"一", "ㄧ", 2e-3}, {"我", "ㄨㄛˇ", 2e-3}, {"風", "ㄈㄥ", 5e-4},
	{"至", "ㄓˋ", 8e-4}, {"製", "ㄓˋ", 2e-4}, {"作", "ㄗㄨㄛˋ", 1e-3}, {"製作", "ㄓˋ ㄗㄨㄛˋ", 5e-4},
	{"之", "ㄓ", 1e-3}, {"前", "ㄑㄧㄢˊ", 8e-4}, {"之前", "ㄓ ㄑㄧㄢˊ", 6e-4},
	{"的", "ㄉㄜ˙", 1.6e-2}, {"了", "ㄌㄜ˙", 5e-3}, {"是", "ㄕˋ", 5e-3}, {"嗎", "ㄇㄚ˙", 2e-3},
	{"嗄", "ㄚˊ", 3e-7},
}

func modDigitSession(t *testing.T, vocabWords ...string) *sessionBox {
	t.Helper()
	t.Setenv("ZC_MOD_TEST", "")
	s := mixedDataBox(t, modData(t, modDigitWords, "hello", "html", "mac"), ipcMixedInput, false, "")
	if len(vocabWords) > 0 {
		addEnglishVocab(t, s, vocabWords...)
	}
	return s
}

func modUpperSession(t *testing.T, on bool) *sessionBox {
	t.Helper()
	if on {
		t.Setenv("ZC_MOD_TEST", "upper")
	} else {
		t.Setenv("ZC_MOD_TEST", "")
	}
	return mixedDataBox(t, modData(t, modUpperWords, "hello", "google", "iphone", "macos"), ipcMixedInput, false, "")
}

func modCommit(t *testing.T, s *sessionBox, keys string) string {
	t.Helper()
	s.typeKeys(keys)
	return s.key(proto.KeyEnter).Commit
}

// 單一個大寫字母後面接注音。
func TestModUpperLetterThenZhuyin(t *testing.T) {
	t.Setenv("ZC_MOD_TEST", "")
	for _, c := range []struct{ keys, want string }{
		{"Pvu;3", "我P想"},
		{"Pz/ ", "我P風"},
		{"Pigvu;3", "我Pig想"},
	} {
		s := mixedSession(t)
		s.reading("ㄨㄛˇ")
		if got := s.typeKeys(c.keys).Text(); got != c.want {
			t.Errorf("%q：%q，想要 %q", c.keys, got, c.want)
		}
	}
}

func TestModUpperLetterKeepsEnglish(t *testing.T) {
	t.Setenv("ZC_MOD_TEST", "")
	for _, word := range []string{"Pig", "Go", "Hi", "Ted", "Yes", "Ok", "F104", "T184", "A320", "C2d4", "B5u4"} {
		s := mixedSession(t)
		s.reading("ㄨㄛˇ")
		s.typeKeys(word)
		if got := s.key(" ").Text(); got != "我"+word+" " && got != "我"+word {
			t.Errorf("%s␣ 應照字面：%q", word, got)
		}
	}
}

// 英文後緊接數字／標點注音鍵，後面接中文且兩音節在詞庫成詞時自動救回（AE54yji4 → AE製作）。
func TestModEnglishDigitWordRescue(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"AE54yji4", "AE製作"},
		{"AE53s/6", "AE只能"},
		{"AE56ru, ", "AE直接"},
		{"AE04su.3", "AE按鈕"},
		{"AE54103", "AE製版"},
		{"AE-6fu,3", "AE而且"},
		{"AE.3-3", "AE偶爾"},
		{"AE5 fu06", "AE之前"},
		{"AE0 5j; ", "AE安裝"},
		{"P54yji4", "P製作"},
		{"C4D54yji4", "C4D製作"},
		{"ae54yji4", "ae製作"},
	} {
		if got := modCommit(t, modDigitSession(t), tc.keys); got != tc.want {
			t.Errorf("%q：%q，要 %q", tc.keys, got, tc.want)
		}
	}
	// 救回的「製」仍保留原按鍵 54：游標放上去按 ↓，候選裡有 54。
	s := modDigitSession(t)
	s.typeKeys("AE54yji4")
	s.send(proto.Request{Type: proto.Cursor, To: 2})
	s.key(proto.KeyDown)
	got := itemTexts(s.key(proto.KeyTab))
	if !slices.Contains(got, "54") {
		t.Errorf("AE製作 的「製」單字候選應有原按鍵 54：%q", got)
	}
}

// 單獨打型號或後面接的中文不成詞時維持原樣。
func TestModEnglishDigitWordKeepsModels(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"AE86", "AE86"}, {"MA87", "MA87"}, {"KD84", "KD84"}, {"PE84", "PE84"}, {"AE54", "AE54"},
		{"F104", "F104"}, {"GPT-4", "GPT-4"}, {"GPT-4o ", "GPT-4o "}, {"lisa0304", "lisa0304"},
		{"AE862k7", "AE86的"}, {"MA87g4", "MA87是"}, {"nina87su3", "nina87你"},
		{"lisa03su3", "lisa03你"}, {"p54cl3", "p54好"}, {"PS5 fu06", "PS5 前"}, {"UE5 5 fu06", "UE5 之前"},
	} {
		if got := modCommit(t, modDigitSession(t), tc.keys); got != tc.want {
			t.Errorf("%q：%q，要 %q", tc.keys, got, tc.want)
		}
	}
}

// 待定的大寫＋數字＋聲調（AE54）按 ↓ 列得出全部同音字（含排第 7 的「製」）；小寫（kevin87）不列。
func TestModPendingDigitTokenOffersAllChars(t *testing.T) {
	s := modDigitSession(t)
	s.typeKeys("AE54")
	snap := s.key(proto.KeyDown)
	got := itemTexts(snap)
	id := slices.IndexFunc(got, func(x string) bool { return x == "AE製" || x == "製" })
	if len(got) < 2 || id < 0 {
		t.Fatalf("AE54 按 ↓ 應列「製」：%q", got)
	}
	s.send(proto.Request{Type: proto.Select, Index: snap.Candidates.Items[id].ID})
	if commit := s.key(proto.KeyEnter).Commit; commit != "AE製" {
		t.Fatalf("選「製」後提交 %q", commit)
	}

	s = modDigitSession(t)
	s.typeKeys("kevin87")
	for _, text := range itemTexts(s.key(proto.KeyDown)) {
		if text == "kevin啊" || text == "kevi挱" || text == "挱" {
			t.Errorf("kevin87 的 ↓ 不該列中文字：%q", text)
		}
	}
}

// 已送進組字區的字面數字（AE542k7 → AE54的、AE5␣283 → AE5 打），移回數字上按 ↓ 換成音節列候選，原按鍵也在清單裡。
func TestModFlushedLiteralDigitOffersZhuyin(t *testing.T) {
	s := modDigitSession(t)
	if got := s.typeKeys("AE542k7").Text(); got != "AE54的" {
		t.Fatalf("前置：不成詞時先是 AE54的，實得 %q", got)
	}
	s.send(proto.Request{Type: proto.Cursor, To: 2})
	snap := s.key(proto.KeyDown)
	got := itemTexts(snap)
	id := slices.Index(got, "製")
	if len(got) < 2 || !slices.Contains(got, "54") || id < 0 {
		t.Fatalf("AE54的 在 5 上按 ↓：%q", got)
	}
	if text := s.send(proto.Request{Type: proto.Select, Index: snap.Candidates.Items[id].ID}).Text(); text != "AE製的" {
		t.Fatalf("選「製」後應顯示 AE製的，實得 %q", text)
	}
	if commit := s.key(proto.KeyEnter).Commit; commit != "AE製的" {
		t.Fatalf("提交 %q", commit)
	}

	s = modDigitSession(t)
	s.typeKeys("AE542k7")
	s.send(proto.Request{Type: proto.Cursor, To: 3})
	snap = s.key(proto.KeyDown)
	if id := slices.Index(itemTexts(snap), "54"); id >= 0 {
		s.send(proto.Request{Type: proto.Select, Index: snap.Candidates.Items[id].ID})
	} else {
		t.Fatalf("在 4 上按 ↓ 應有原按鍵 54：%q", itemTexts(snap))
	}
	if commit := s.key(proto.KeyEnter).Commit; commit != "AE54的" {
		t.Fatalf("選原按鍵 54 應維持 AE54的：%q", commit)
	}

	s = modDigitSession(t)
	s.typeKeys("AE5 283")
	s.send(proto.Request{Type: proto.Cursor, To: 2})
	snap = s.key(proto.KeyDown)
	got = itemTexts(snap)
	id = slices.Index(got, "之")
	if len(got) < 2 || !slices.Contains(got, "5 ") || id < 0 {
		t.Fatalf("AE5 打 在 5 上按 ↓：%q", got)
	}
	s.send(proto.Request{Type: proto.Select, Index: snap.Candidates.Items[id].ID})
	if commit := s.key(proto.KeyEnter).Commit; commit != "AE之打" {
		t.Fatalf("選「之」後提交 %q", commit)
	}

	for _, keys := range []string{"2025", "AE5400"} {
		s = modDigitSession(t)
		s.typeKeys(keys)
		s.send(proto.Request{Type: proto.Cursor, To: 2})
		for _, text := range itemTexts(s.key(proto.KeyDown)) {
			if text == "之" || text == "至" {
				t.Errorf("%q 在索引 2 按 ↓ 不應列中文字：%q", keys, text)
			}
		}
	}
}

// 把 AE 加進「我的詞彙」後，AE54、AE542k7、AE5␣ 都直接切開；AE86 與 AE.␣ 照字面。
func TestModVocabEnglishSplitsDigitZhuyin(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"AE54", "AE至"},
		{"AE54yji4", "AE製作"},
		{"AE542k7", "AE至的"},
		{"AE5 fu06", "AE之前"},
		{"AE ", "AE "},
		{"AE. ", "AE. "},
		{"AE86", "AE86"},
	} {
		if got := modCommit(t, modDigitSession(t, "AE"), tc.keys); got != tc.want {
			t.Errorf("vocab=AE 時 %q：%q，要 %q", tc.keys, got, tc.want)
		}
	}
}

// 網址、郵件帳號裡的數字照官方 #249 保留原文，改裝的補救不切；離開網址後照常補救。
func TestModDomainKeepsDigits(t *testing.T) {
	for _, upper := range []string{"", "upper"} {
		for _, tc := range []struct{ keys, want string }{
			{"hello://AE54yji4", "hello://AE54yji4"},
			{"hello://AE54103", "hello://AE54103"},
			{"hello@AE54yji4", "hello@AE54yji4"},
			{"hello@AE5 fu06", "hello@AE5 前"},
			{"hello@AE.com AE54yji4", "hello@AE.com AE製作"},
		} {
			s := modDigitSession(t)
			if upper != "" {
				t.Setenv("ZC_MOD_TEST", upper)
				s = mixedDataBox(t, modData(t, modDigitWords, "hello", "html", "mac"), ipcMixedInput, false, "")
			}
			if got := modCommit(t, s, tc.keys); got != tc.want {
				t.Errorf("upper=%q %q：%q，要 %q", upper, tc.keys, got, tc.want)
			}
		}
	}
}

// 倚天 41 鍵的混打（官方 #158）照官方判斷：改裝的補救依標準排列設計，不拿標準排列的鍵位去讀倚天的按鍵。
func TestModEtenFollowsOfficial(t *testing.T) {
	eten := func() *sessionBox {
		t.Setenv("ZC_MOD_TEST", "")
		return mixedDataBox(t, modData(t, modDigitWords, "hello"), ipcMixedInput|ipcEtenLayout, false, "")
	}
	for _, tc := range []struct{ keys, want string }{
		{"AE54", "AE54"}, {"AE54 ", "AE54 "}, {"hellone3", "hello你"}, {"AEne3", "AE你"},
	} {
		if got := modCommit(t, eten(), tc.keys); got != tc.want {
			t.Errorf("倚天 %q：%q，要 %q", tc.keys, got, tc.want)
		}
	}
	s := eten()
	s.typeKeys("AE54 ")
	s.send(proto.Request{Type: proto.Cursor, To: 2})
	for _, text := range itemTexts(s.key(proto.KeyDown)) {
		if text == "至" || text == "製" {
			t.Errorf("倚天的 54 不是 ㄓˋ，↓ 不應列 %q", text)
		}
	}
}

// 全大寫後快打反序兩鍵組成常用字（HTMLk27 → HTML的、MACkx7 → MAC了）；小寫維持照字面。
func TestModCapsSwappedKeys(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"HTMLk27", "HTML的"},
		{"IMAXkx7", "IMAX了"},
		{"MACkx7", "MAC了"},
		{"AEk27", "AE的"},
		{"hellok27", "hellok27"},
	} {
		if got := modCommit(t, modDigitSession(t), tc.keys); got != tc.want {
			t.Errorf("%q：%q，要 %q", tc.keys, got, tc.want)
		}
	}
}

// Shift＋大寫不併入混打：大寫字母直接定案，放開後緊接的注音照正常處理；不按 Shift 的混打維持原樣。
func TestModShiftUpperLiteral(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{"OKi ", "OK喔"},
		{"OKi7", "OK喔"},
		{"ji3OKi ", "我OK喔"},
		{"OKu ", "OK一"},
		{"OKa87", "OK嗎"},
		{"OKg4", "OK是"},
		{"OK ji3", "OK 我"},
		{"AE54yji4", "AE製作"},
		{"AE54", "AE至"},
		{"AE5 fu06", "AE之前"},
		{"HTMLk27", "HTML的"},
		{"MACkx7", "MAC了"},
		{"P2k7", "P的"},
		{"Pz/ ", "P風"},
		{"C4D54yji4", "C4D製作"},
		{"AE86", "AE86"},
		{"AE862k7", "AE86的"},
		{"hello ", "hello "},
		{"helloji3", "hello我"},
		{"Google ", "Google "},
		{"iPhone ", "iPhone "},
		{"macOS ", "macOS "},
	} {
		if got := modCommit(t, modUpperSession(t, true), tc.keys); got != tc.want {
			t.Errorf("%q：%q，要 %q", tc.keys, got, tc.want)
		}
	}

	s := modUpperSession(t, true)
	s.typeKeys("OKi ")
	got := itemTexts(s.key(proto.KeyDown))
	if !slices.Contains(got, "噢") || !slices.Contains(got, "i ") {
		t.Errorf("OK喔 按 ↓ 應有同音字與原按鍵：%q", got)
	}

	if commit := modCommit(t, modUpperSession(t, false), "OKi "); commit != "OKi " {
		t.Errorf("關閉時 OKi␣：%q，要 %q", commit, "OKi ")
	}
}

// 開著 Shift＋大寫時，磁碟機路徑照官方保留半形；大寫詞後面的 \ 照舊是頓號。
func TestModDrivePath(t *testing.T) {
	for _, tc := range []struct{ keys, want string }{
		{`C:\Users`, `C:\Users`},
		{`D:\`, `D:\`},
		{`ji3C:\Users`, `我C:\Users`},
		{`OK\AE`, `OK、AE`},
		{`OK:`, `OK：`},
	} {
		if got := modCommit(t, modUpperSession(t, true), tc.keys); got != tc.want {
			t.Errorf("%q：%q，要 %q", tc.keys, got, tc.want)
		}
	}
}

func modToggleSession(t *testing.T, mixed bool) *sessionBox {
	t.Helper()
	t.Setenv("ZC_MOD_TEST", "toggle")
	if mixed {
		return mixedSession(t)
	}
	return openBox(t, sessiontest.Basic, 0)
}

// 切換中英時結束組字。
func TestModToggleEndsEnglishLiteralComposition(t *testing.T) {
	s := modToggleSession(t, true)
	s.typeKeys("pvw")
	snap := s.send(proto.Request{Type: proto.Toggle})
	if snap.Mode != proto.ModeEnglish || snap.Commit != "pvw" || snap.Text() != "" {
		t.Fatalf("切換應送出組字並關閉組字區：%+v", snap)
	}
	if next := s.key("v"); next.Handled {
		t.Fatalf("切到英文後的按鍵應交給程式：%+v", next)
	}
}

func TestModToggleDropsPendingKeepsComposed(t *testing.T) {
	s := modToggleSession(t, false)
	pendingAfterWo(s)
	snap := s.send(proto.Request{Type: proto.Toggle})
	if snap.Commit != "我" || snap.Text() != "" || snap.Mode != proto.ModeEnglish {
		t.Fatalf("送出已組好的字、丟掉沒打完的注音：%+v", snap)
	}
	back := s.send(proto.Request{Type: proto.Toggle, Restore: true})
	if back.Text() != "" || back.Mode != proto.ModeZhuyin || back.Commit != "" {
		t.Fatalf("切回注音：%+v", back)
	}
}

func TestModToggleOnlyPendingCommitsNothing(t *testing.T) {
	s := modToggleSession(t, true)
	s.key("p")
	snap := s.send(proto.Request{Type: proto.Toggle})
	if snap.Commit != "" || snap.Text() != "" {
		t.Fatalf("只有沒打完的注音：清掉、不送出：%+v", snap)
	}
}

func TestModToggleFromEnglishCommitsTypedText(t *testing.T) {
	s := modToggleSession(t, false)
	s.reading("ㄨㄛˇ")
	s.send(proto.Request{Type: proto.Toggle})
	if snap := s.key("a"); snap.Handled && snap.Text() != "" {
		t.Fatalf("英文模式沒在組字時字母不進組字區：%+v", snap)
	}
	if snap := s.send(proto.Request{Type: proto.Toggle}); snap.Mode != proto.ModeZhuyin || snap.Commit != "" {
		t.Fatalf("切回注音：%+v", snap)
	}
}

func TestModToggleOffKeepsOriginalBehavior(t *testing.T) {
	t.Setenv("ZC_MOD_TEST", "")
	s := mixedSession(t)
	s.typeKeys("pvw")
	if snap := s.send(proto.Request{Type: proto.Toggle}); snap.Commit != "" || snap.Text() != "pvw" {
		t.Fatalf("關閉時維持原本做法：%+v", snap)
	}
}

func TestModModeRequestUnaffected(t *testing.T) {
	s := modToggleSession(t, false)
	pendingAfterWo(s)
	if snap := s.send(proto.Request{Type: proto.Mode, On: true}); snap.Commit != "" {
		t.Fatalf("mode 請求不送出：%+v", snap)
	}
}
