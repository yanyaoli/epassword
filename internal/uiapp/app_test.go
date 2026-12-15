package uiapp

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type memoryStorage struct {
	salt  string
	route string
}

func (m *memoryStorage) LoadSalt() string     { return m.salt }
func (m *memoryStorage) SaveSalt(s string)    { m.salt = s }
func (m *memoryStorage) InitialRoute() string { return m.route }

func TestMatrixUISidebarSaltAndNoHistory(t *testing.T) {
	store := &memoryStorage{}
	tt := ui.NewTester(NewViewWithStorage(store), 580, 560)

	// Initial badge is 未加盐, no history section, no placeholder examples
	if !tt.HasText("[○ 未加盐]") {
		t.Fatalf("expected [○ 未加盐] badge, got %q", tt.Texts())
	}
	if tt.HasText("最近使用") || tt.HasText("矩阵字符0") || tt.HasText("平台或关键词") {
		t.Fatalf("unexpected removed UI text in %q", tt.Texts())
	}
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "github") || strings.Contains(txt, "wechat") || strings.Contains(txt, "alipay") {
			t.Fatalf("unexpected example text in UI: %q", txt)
		}
	}

	// Focus platform input and type keyword
	if err := tt.Focus("INPUT"); err != nil {
		t.Fatal(err)
	}
	tt.Type("github")

	// Default is old version
	if err := tt.Click("复制密码"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "Ku6$_5(La8M6m0kG" {
		t.Fatalf("v1 old clipboard = %q, want Ku6$_5(La8M6m0kG", got)
	}

	// Click bottom dot ("切换新版") in left sidebar -> !@#$ only
	if err := tt.Click("切换新版"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("[新版: A-Z a-z 0-9 !@#$]") {
		t.Fatalf("expected new version tag, got %q", tt.Texts())
	}
	if err := tt.Click("复制密码"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "Ku6@Q5YV48q66G4Q" {
		t.Fatalf("v1 new clipboard = %q, want Ku6@Q5YV48q66G4Q", got)
	}

	// Scroll up switches back to old version
	tt.Scroll(ui.Point{X: 300, Y: 300}, 0, -20)
	if err := tt.Click("复制密码"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "Ku6$_5(La8M6m0kG" {
		t.Fatalf("after scroll up clipboard = %q, want Ku6$_5(La8M6m0kG", got)
	}

	// Scroll down switches to new version (after cooldown)
	time.Sleep(200 * time.Millisecond)
	tt.Scroll(ui.Point{X: 300, Y: 300}, 0, 20)
	if err := tt.Click("复制密码"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "Ku6@Q5YV48q66G4Q" {
		t.Fatalf("after scroll down clipboard = %q, want Ku6@Q5YV48q66G4Q", got)
	}

	// Open salt panel by clicking badge, then close by clicking badge again
	if err := tt.Click("切换个人暗盐设置"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("[ 保存 ]") || !tt.HasText("[ 清空 ]") {
		t.Fatalf("expected salt panel buttons, got %q", tt.Texts())
	}
	if err := tt.Click("切换个人暗盐设置"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("[ 保存 ]") {
		t.Fatalf("expected clicking badge to close salt panel, got %q", tt.Texts())
	}

	// Open salt panel, enter salt, click right button 保存 -> saves & closes panel
	if err := tt.Click("切换个人暗盐设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("个人暗盐"); err != nil {
		t.Fatal(err)
	}
	tt.Type("my-secret-pepper-phrase")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("[ 保存 ]") {
		t.Fatalf("expected clicking 保存 to close salt panel")
	}
	if !tt.HasText("[● 已加盐]") {
		t.Fatalf("expected [● 已加盐] badge, got %q", tt.Texts())
	}
	if store.salt != "my-secret-pepper-phrase" {
		t.Fatalf("stored salt = %q, want my-secret-pepper-phrase", store.salt)
	}

	// Wait briefly for background v2 PBKDF2 goroutine to post result
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		_ = tt.Click("复制密码")
		if tt.Clipboard() == "L4@4383nIt2AnZa0" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if got := tt.Clipboard(); got != "L4@4383nIt2AnZa0" {
		t.Fatalf("v2 new clipboard = %q, want L4@4383nIt2AnZa0", got)
	}

	// Open salt panel, click left button 清空 -> clears salt & closes panel
	if err := tt.Click("切换个人暗盐设置"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("清空"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("[ 清空 ]") || !tt.HasText("[○ 未加盐]") || store.salt != "" {
		t.Fatalf("expected salt cleared and panel closed, salt=%q texts=%q", store.salt, tt.Texts())
	}

	// Reactive hygiene checks
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("invalid owned writes: %v", w)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}
