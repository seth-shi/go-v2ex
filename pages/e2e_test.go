package pages

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/cvt"
	"github.com/mitchellh/go-homedir"
	"github.com/seth-shi/go-v2ex/v2/model"
	"github.com/stretchr/testify/require"
)

func TestEndToEndProgramInteractiveFlow(t *testing.T) {
	useTemporaryHistory(t)

	tmpHome := t.TempDir()
	prevDisableCache := homedir.DisableCache
	homedir.DisableCache = true
	homedir.Reset()
	t.Cleanup(func() {
		homedir.DisableCache = prevDisableCache
		homedir.Reset()
	})
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOME", tmpHome)
	t.Setenv("HOMEDRIVE", "")
	t.Setenv("HOMEPATH", "")

	// Seed a mock-env config with OnboardingDone=false so we exercise:
	// Splash/Welcome -> Onboarding save -> V2 mock Topics -> Pagination ->
	// Detail (Glamour v2 + Viewport v2 + Reply pagination) -> History ->
	// Help -> Boss key (Space + Progress v2 + Spinner v2) ->
	// Settings (Textinput v2 + comma input) -> Footer toggle (BubbleUp v2 toast) -> Quit.
	initialCfg := &model.FileConfig{
		Token:          "mock-token",
		MyNodes:        "programmer,qna",
		Timeout:        2,
		ActiveTab:      7, // 问与答 (mocked in api/mock_response.go)
		ShowMode:       0,
		Env:            "mock",
		OnboardingDone: false,
	}
	cfgBytes, err := json.Marshal(initialCfg)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(tmpHome, ".go-v2ex.json"), cfgBytes, 0600))

	emu := cvt.NewSafeEmulator(100, 30)
	t.Cleanup(func() { _ = emu.Close() })

	ui := NewUI("99.99.99")
	p := tea.NewProgram(
		ui,
		tea.WithInput(emu),
		tea.WithOutput(emu),
		tea.WithWindowSize(100, 30),
	)

	errCh := make(chan error, 1)
	go func() {
		_, runErr := p.Run()
		errCh <- runErr
	}()

	waitForScreen := func(substr string, timeout time.Duration) string {
		t.Helper()
		deadline := time.Now().Add(timeout)
		for time.Now().Before(deadline) {
			screen := emu.Render()
			if strings.Contains(screen, substr) {
				return screen
			}
			time.Sleep(40 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %q on screen; current screen:\n%s", substr, emu.Render())
		return ""
	}

	// 1. Welcome screen & declarative AltScreen
	waitForScreen("欢迎使用终端版 V2EX", 5*time.Second)
	require.True(t, emu.IsAltScreen(), "AltScreen must be active via declarative tea.View")

	// 2. Press Enter to finish onboarding and load mock Q&A topics
	emu.SendText("\r")
	waitForScreen("尝试写了一个 Gameboy 模拟器", 6*time.Second)

	// 3. Test pagination right ('d') and left ('a')
	emu.SendText("d")
	waitForScreen("第 2 / 2 页", 4*time.Second)
	waitForScreen("如果有云电脑这种东西", 4*time.Second)
	emu.SendText("a")
	waitForScreen("第 1 / 2 页", 4*time.Second)
	waitForScreen("尝试写了一个 Gameboy 模拟器", 4*time.Second)

	// 4. Press Enter to open topic 560297 detail page (Glamour v2 + Replies page 1)
	emu.SendText("\r")
	waitForScreen("42 回复", 6*time.Second)
	waitForScreen("1/3 • 42条", 6*time.Second)

	// 4b. Press 'r' to decode images in topic 560297 and verify ANSImage pixel block renders visibly on screen!
	emu.SendText("r")
	waitForScreen("图片解码 #EJV1sO.png", 5*time.Second)
	waitForScreen("▄", 5*time.Second)

	// 5. Press Enter inside detail page to load page 2 of replies, then press 'c' to jump straight past decoded images to comments!
	emu.SendText("\r")
	waitForScreen("2/3 • 42条", 6*time.Second)
	emu.SendText("c")
	waitForScreen("42 条回复", 4*time.Second)
	waitForScreen("已加载 40", 4*time.Second)

	// 6. Return to topicPage via 'q'
	emu.SendText("q")
	waitForScreen("尝试写了一个 Gameboy 模拟器", 4*time.Second)

	// 7. Open local history via 'v', verify visited topic is listed, then 'q' back
	emu.SendText("v")
	waitForScreen("阅读历史", 4*time.Second)
	waitForScreen("尝试写了一个 Gameboy 模拟器", 4*time.Second)
	emu.SendText("q")
	waitForScreen("问与答", 4*time.Second)

	// 8. Open help page via '?', then close via Esc (verifying Esc closes modal instead of killing app!)
	emu.SendText("?")
	waitForScreen("快捷键与操作指南", 4*time.Second)
	emu.SendText("\x1b")
	waitForScreen("尝试写了一个 Gameboy 模拟器", 4*time.Second)

	// 9. Open Boss page via Space, let progress animate, close via Space
	emu.SendText(" ")
	waitForScreen("依赖安装程序", 4*time.Second)
	time.Sleep(300 * time.Millisecond)
	emu.SendText(" ")
	waitForScreen("尝试写了一个 Gameboy 模拟器", 4*time.Second)

	// 10. Open single-screen Settings via ',', Tab to MyNodes text & type ',go',
	// then Tab to inline quick-pick node checkboxes and press SPACE to check '分享创造' ('create')!
	emu.SendText(",")
	waitForScreen("偏好设置", 4*time.Second)
	emu.SendText("\t,go")
	waitForScreen("programmer,qna,go", 4*time.Second)
	// Tab into quick-pick node checkboxes (cursor starts at index 0='programmer', move right twice to index 2='create')
	emu.SendText("\t")
	emu.SendKey(cvt.KeyPressEvent{Code: tea.KeyRight})
	emu.SendKey(cvt.KeyPressEvent{Code: tea.KeyRight})
	emu.SendText(" ")
	waitForScreen("programmer,qna,go,create", 4*time.Second)
	// Exit Settings via Esc (must return to topicPage, NOT quit app!)
	emu.SendText("\x1b")
	waitForScreen("尝试写了一个 Gameboy 模拟器", 4*time.Second)

	// 11. Toggle footer mode via '=' (triggers BubbleUp v2 toast alert)
	emu.SendText("=")
	waitForScreen("隐藏请求限制", 4*time.Second)

	// 12. Press 'q' on topicPage to quit cleanly
	emu.SendText("q")

	select {
	case runErr := <-errCh:
		require.NoError(t, runErr)
	case <-time.After(4 * time.Second):
		t.Fatalf("program did not exit cleanly; last screen:\n%s", emu.Render())
	}
}
