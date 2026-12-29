package settings

// 0c-ime-mod：個人改裝的設定，存在設定檔的保留成員（extra）裡，不改原本的結構與讀寫流程。
// 官方版讀到這些鍵會當成不認得的欄位原樣保留，所以裝回官方版、再裝回改裝版時設定不會遺失。

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/0c-biggo/0c-ime/internal/product"
)

const (
	modEndOnToggleKey        = "end_composition_on_toggle" // 設定檔欄位
	modShiftUpperLiteralKey  = "shift_upper_literal"
	modEnglishAppsKey        = "english_apps"
	ModEndOnToggleItem       = "end-composition-on-toggle" // 命令列／設定程式的鍵
	ModShiftUpperLiteralItem = "shift-upper-literal"
	ModEnglishAppsItem       = "english-apps"
	modMaxApps               = 64
	modMaxAppLen             = 128
)

func (s Settings) modExtra() map[string]json.RawMessage {
	kept := map[string]json.RawMessage{}
	if s.extra != "" {
		_ = json.Unmarshal([]byte(s.extra), &kept)
	}
	return kept
}

func (s *Settings) modSetExtra(key string, value any) error {
	kept := s.modExtra()
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	kept[key] = raw
	b, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	s.extra = string(b)
	return nil
}

// EndOnToggle：單按 Shift 切換中英時結束組字（送出已組好的字、清掉沒打完的注音）。預設開啟。
func (s Settings) EndOnToggle() bool {
	raw, ok := s.modExtra()[modEndOnToggleKey]
	if !ok {
		return true
	}
	var v bool
	if json.Unmarshal(raw, &v) != nil {
		return true
	}
	return v
}

// ShiftUpperLiteral：中英混打中按住 Shift 打的大寫字母直接定案，不併進混打待定串。預設開啟。
func (s Settings) ShiftUpperLiteral() bool {
	raw, ok := s.modExtra()[modShiftUpperLiteralKey]
	if !ok {
		return true
	}
	var v bool
	if json.Unmarshal(raw, &v) != nil {
		return true
	}
	return v
}

// EnglishApps：一律從英文開始的程式（執行檔名稱，不分大小寫）。
func (s Settings) EnglishApps() []string {
	raw, ok := s.modExtra()[modEnglishAppsKey]
	if !ok {
		return nil
	}
	var list []string
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	return normalizeApps(list)
}

// normalizeApps 去掉空白、路徑與重複（不分大小寫），保留原本的大小寫與順序。
func normalizeApps(list []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range list {
		name = strings.TrimSpace(name)
		if i := strings.LastIndexAny(name, `\/`); i >= 0 {
			name = name[i+1:]
		}
		if name == "" || len(name) > modMaxAppLen || strings.ContainsAny(name, "|\"<>:*?\t\r\n") {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
		if len(out) == modMaxApps {
			break
		}
	}
	return out
}

// modAppLabels 整理「開著的程式」：同一個執行檔只留一個（不分大小寫，有程式名稱的優先），不合清單格式的略過。
func modAppLabels(list [][2]string) map[string]string {
	out, names := map[string]string{}, map[string]string{}
	for _, app := range list {
		exe := normalizeApps(app[:1])
		if len(exe) == 0 {
			continue
		}
		key, label := strings.ToLower(exe[0]), strings.TrimSpace(app[1])
		if old, ok := names[key]; ok {
			if out[old] == "" {
				out[old] = label
			}
			continue
		}
		names[key], out[exe[0]] = exe[0], label
	}
	return out
}

func modHex4(v uint16) string { return fmt.Sprintf("%04x", v) }

// modSpecs 是改裝的設定項。只給靈犀注音；靈犀字根（-tags zigen）照官方原樣。
func modSpecs() []spec {
	if product.Zigen {
		return nil
	}
	return []spec{
		{ModEndOnToggleItem, "切換中英時結束組字", "切換時關掉懸浮視窗，之後按鍵直接給程式。", "on", []string{"on", "off"},
			func(s Settings) string { return onOff(s.EndOnToggle()) }},
		{ModShiftUpperLiteralItem, "Shift＋大寫不併入混打", "中英混打時，按住 Shift 打的大寫直接定案，放開後照正常注音處理。", "on", []string{"on", "off"},
			func(s Settings) string { return onOff(s.ShiftUpperLiteral()) }},
		// 值是以 | 分隔的執行檔名稱；設定程式另外畫成清單。
		{ModEnglishAppsItem, "一律從英文開始的程式", "這些程式一開就是英文，打中文再按 Shift。", "", []string{""},
			func(s Settings) string { return strings.Join(s.EnglishApps(), "|") }},
	}
}

// modSet 處理改裝的兩項；不是這兩項時回 handled=false，交回原本的 Set。
func (s *Settings) modSet(key, value string) (bool, error) {
	if product.Zigen {
		return false, nil
	}
	switch key {
	case ModEndOnToggleItem:
		if value != "on" && value != "off" {
			return true, &SetError{Code: CodeInvalidValue, Key: key, Msg: key + " 只接受 on 或 off"}
		}
		return true, s.modSetExtra(modEndOnToggleKey, value == "on")
	case ModShiftUpperLiteralItem:
		if value != "on" && value != "off" {
			return true, &SetError{Code: CodeInvalidValue, Key: key, Msg: key + " 只接受 on 或 off"}
		}
		return true, s.modSetExtra(modShiftUpperLiteralKey, value == "on")
	case ModEnglishAppsItem:
		var list []string
		if strings.TrimSpace(value) != "" && value != "none" {
			list = strings.Split(value, "|")
		}
		apps := normalizeApps(list)
		if len(list) > 0 && len(apps) == 0 {
			return true, &SetError{Code: CodeInvalidValue, Key: key, Msg: fmt.Sprintf("%s 的程式名稱不正確：%q", key, value)}
		}
		if apps == nil {
			apps = []string{}
		}
		return true, s.modSetExtra(modEnglishAppsKey, apps)
	}
	return false, nil
}

// ModAppListed 回報執行檔名稱是否在清單中（不分大小寫）。
func ModAppListed(apps []string, exe string) bool {
	return slices.ContainsFunc(apps, func(a string) bool { return strings.EqualFold(a, exe) })
}

// EnglishAppsJoined 是給外殼的清單（以 | 分隔）。
func (s Settings) EnglishAppsJoined() string { return strings.Join(s.EnglishApps(), "|") }
