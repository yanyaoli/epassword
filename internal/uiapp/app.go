package uiapp

import (
	"math"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/yanyaoli/epassword/internal/crypto"
)

type Storage interface {
	LoadSalt() string
	SaveSalt(string)
	InitialRoute() string
}

type encryptKey struct {
	Input   string
	Version crypto.CharSetVersion
	Salt    string
}

var (
	bgSolid        = s.Hex("#070a08")
	matrixSurface  = s.Hex("#0c120e")
	matrixFocusBg  = s.Hex("#0f1712")
	matrixBorder   = s.Hex("#1e2f24")
	matrixBorderHi = s.Hex("#2e4a38")
	matrixGreen    = s.Hex("#22c55e")
	matrixGlowText = s.Hex("#4ade80")
	matrixText     = s.Hex("#dcfce7")
	matrixMuted    = s.Hex("#648270")
	matrixDim      = s.Hex("#2b4234")
	matrixDanger   = s.Hex("#f87171")

	viewportStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(bgSolid),
		s.Font("monospace"),
		s.TextColor(matrixText),
	)
	pageStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(24, 24, 24, 78),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	workspaceStyle = s.Of(
		s.Width(s.Fill),
		s.MaxWidth(480),
		s.Gap(14),
	)
	headerRow = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(12),
	)
	titleStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(17),
		s.FontWeight(s.Bold),
		s.LetterSpacing(1.4),
		s.TextColor(matrixGlowText),
	)
	badgeBase = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(6),
		s.Padding(5, 10),
		s.Radius(2),
		s.BorderWidth(1),
		s.BorderColor(matrixBorder),
		s.Background(matrixSurface),
		s.TextColor(matrixMuted),
		s.Font("monospace"),
		s.FontSize(12),
		s.Cursor(s.CursorPointer),
		s.Hover(
			s.BorderColor(matrixBorderHi),
			s.TextColor(matrixText),
		),
	)
	badgeSalted = s.Of(
		badgeBase,
		s.BorderColor(matrixGreen),
		s.Background(s.RGBA(34, 197, 94, 0.12)),
		s.TextColor(matrixGlowText),
		s.Hover(
			s.BorderColor(matrixGlowText),
			s.Background(s.RGBA(34, 197, 94, 0.2)),
		),
	)
	matrixRuleStyle = s.Of(
		s.Width(s.Fill),
		s.SingleLine(true),
		s.Font("monospace"),
		s.FontSize(11),
		s.TextColor(matrixDim),
	)
	saltPanelStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(12),
		s.Gap(10),
		s.Radius(2),
		s.Background(matrixSurface),
		s.BorderWidth(1),
		s.BorderColor(matrixBorder),
	)
	matrixPanelStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(14),
		s.Radius(2),
		s.Background(matrixSurface),
		s.BorderWidth(1),
		s.BorderColor(matrixBorder),
	)
	labelRowStyle = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(8),
	)
	sectionTagStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.TextColor(matrixMuted),
	)
	versionMetaStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(11),
		s.TextColor(matrixGlowText),
	)
	asciiInputRow = s.Of(
		s.Width(s.Fill),
		s.MinHeight(42),
		s.Padding(4, 6, 4, 10),
		s.Gap(6),
		s.Align(s.Center),
		s.Radius(2),
		s.Background(bgSolid),
		s.BorderWidth(1),
		s.BorderColor(matrixBorder),
		s.Hover(s.BorderColor(matrixBorderHi)),
		s.FocusWithin(
			s.BorderColor(matrixGreen),
			s.Background(matrixFocusBg),
		),
	)
	promptGlyphStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(14),
		s.FontWeight(s.Bold),
		s.TextColor(matrixGreen),
	)
	bareInputStyle = s.Of(
		s.Grow(1),
		s.Width(0),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Padding(5, 0),
		s.Font("monospace"),
		s.FontSize(14),
		s.TextColor(matrixText),
		s.Cursor(s.CursorText),
	)
	asciiCmdBtn = s.Of(
		s.Padding(5, 8),
		s.Radius(2),
		s.Background(matrixSurface),
		s.BorderWidth(1),
		s.BorderColor(matrixBorder),
		s.TextColor(matrixMuted),
		s.Font("monospace"),
		s.FontSize(12),
		s.Cursor(s.CursorPointer),
		s.Hover(
			s.BorderColor(matrixGreen),
			s.TextColor(matrixGlowText),
		),
	)
	asciiClearActionBtn = s.Of(
		s.Grow(1),
		s.Height(34),
		s.Radius(2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(bgSolid),
		s.BorderWidth(1),
		s.BorderColor(matrixBorder),
		s.TextColor(matrixMuted),
		s.Font("monospace"),
		s.FontSize(12),
		s.Cursor(s.CursorPointer),
		s.Hover(
			s.BorderColor(matrixDanger),
			s.TextColor(matrixDanger),
		),
	)
	asciiSaveActionBtn = s.Of(
		s.Grow(1),
		s.Height(34),
		s.Radius(2),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.RGBA(34, 197, 94, 0.14)),
		s.BorderWidth(1),
		s.BorderColor(matrixGreen),
		s.TextColor(matrixGlowText),
		s.Font("monospace"),
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		s.Hover(
			s.Background(s.RGBA(34, 197, 94, 0.24)),
			s.TextColor(matrixText),
		),
	)
	matrixCopyBtnStyle = s.Of(
		s.Padding(6, 12),
		s.Radius(2),
		s.Background(s.RGBA(34, 197, 94, 0.14)),
		s.BorderWidth(1),
		s.BorderColor(matrixGreen),
		s.TextColor(matrixGlowText),
		s.Font("monospace"),
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.RGBA(34, 197, 94, 0.24))),
	)
	matrixCopiedBtnStyle = s.Of(
		matrixCopyBtnStyle,
		s.Background(matrixGreen),
		s.TextColor(bgSolid),
	)
	hintStyle = s.Of(
		s.Font("monospace"),
		s.FontSize(11),
		s.TextColor(matrixMuted),
	)

	leftSidebarWrapStyle = s.Of(
		s.Position(s.Absolute),
		s.Left(12),
		s.Top(0),
		s.Bottom(0),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.ZIndex(10),
	)
	leftSidebarRailStyle = s.Of(
		s.Padding(8, 6),
		s.Gap(8),
		s.Radius(2),
		s.Background(matrixSurface),
		s.BorderWidth(1),
		s.BorderColor(matrixBorder),
		s.Align(s.Center),
	)
	dotItemStyle = s.Of(
		s.Direction(s.Vertical),
		s.Align(s.Center),
		s.Gap(4),
		s.Padding(5, 5),
		s.Radius(2),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.RGBA(34, 197, 94, 0.08))),
	)
)

// WindowOptions returns the recommended desktop/web window configuration.
func WindowOptions() mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:     "EPASSWORD",
		Width:     580,
		Height:    560,
		MinWidth:  380,
		MinHeight: 440,
		StateKey:  "main",
		Content:   ui.View(NewView()),
	}
}

// NewView returns the root MyGo UI view using platform storage.
func NewView() func() {
	return NewViewWithStorage(defaultStorage())
}

// NewViewWithStorage creates the root MyGo UI view with an explicit Storage implementation.
func NewViewWithStorage(store Storage) func() {
	return func() {
		c := ui.Current()
		ui.Effect(func() {
			c.SetTheme(ui.DarkTheme().WithPreferences(c.Preferences()))
		})

		initialSalt := ""
		initialRoute := ""
		if store != nil {
			initialSalt = crypto.NormalizePersonalSalt(store.LoadSalt())
			initialRoute = store.InitialRoute()
		}

		inputText := ui.NewSignal("")
		outputText := ui.NewSignal("")
		activeSalt := ui.NewSignal(initialSalt)
		saltDraft := ui.NewSignal(initialSalt)
		showSalt := ui.NewSignal(false)
		saltPanelOpen := ui.NewSignal(false)
		version := ui.NewSignal(crypto.VersionOld)
		computing := ui.NewSignal(false)
		copiedFeedback := ui.NewSignal(false)

		var computeSeq atomic.Uint64
		var cancelCopyReset func()
		var lastScrollSwitch time.Time

		switchVersion := func(next crypto.CharSetVersion, showNotice bool) {
			if version.Peek() == next {
				return
			}
			version.Set(next)
			if showNotice {
				if next == crypto.VersionNew {
					c.Toast("已切换至新版（常用符号 !@#$）")
				} else {
					c.Toast("已切换至旧版（经典全符号）")
				}
			}
		}

		copyOutput := func() {
			pwd := outputText.Peek()
			if pwd == "" {
				c.Toast("暂无可复制内容")
				return
			}
			c.WriteClipboard(pwd)
			copiedFeedback.Set(true)
			if cancelCopyReset != nil {
				cancelCopyReset()
			}
			cancelCopyReset = c.After(1500*time.Millisecond, func() {
				copiedFeedback.Set(false)
			})
			c.Toast("已复制到剪贴板")
		}

		generateRandom := func(notify bool) {
			randomInput, err := crypto.GenerateRandomPassword(12, version.Peek())
			if err != nil {
				c.Toast("随机生成失败")
				return
			}
			inputText.Set(randomInput)
			if notify {
				c.Toast("已生成随机密码")
			}
		}

		clearInput := func() {
			computeSeq.Add(1)
			computing.Set(false)
			inputText.Set("")
			outputText.Set("")
		}

		saveSalt := func() {
			normalized := crypto.NormalizePersonalSalt(saltDraft.Peek())
			saltDraft.Set(normalized)
			activeSalt.Set(normalized)
			if store != nil {
				store.SaveSalt(normalized)
			}
			saltPanelOpen.Set(false)

			if normalized != "" {
				c.Toast("已保存暗盐（已加盐 · v2）")
			} else {
				c.Toast("已清除暗盐（未加盐 · v1）")
			}
		}

		clearSalt := func() {
			saltDraft.Set("")
			activeSalt.Set("")
			if store != nil {
				store.SaveSalt("")
			}
			saltPanelOpen.Set(false)
			c.Toast("已清空暗盐（未加盐 · v1）")
		}

		// Reactive password calculation on input/version/salt change
		ui.Watch(func() encryptKey {
			return encryptKey{
				Input:   strings.TrimSpace(inputText.Get()),
				Version: version.Get(),
				Salt:    activeSalt.Get(),
			}
		}, func(k, _ encryptKey) {
			seq := computeSeq.Add(1)
			if k.Input == "" {
				computing.Set(false)
				outputText.Set("")
				return
			}

			if k.Salt == "" {
				res, err := crypto.EncryptPassword(k.Input, crypto.EncryptOptions{
					Version: k.Version,
				})
				if err == nil && computeSeq.Load() == seq {
					computing.Set(false)
					outputText.Set(res.Password)
				}
				return
			}

			computing.Set(true)
			go func(mySeq uint64, req encryptKey) {
				res, err := crypto.EncryptPassword(req.Input, crypto.EncryptOptions{
					Version:      req.Version,
					PersonalSalt: req.Salt,
				})
				c.Post(func() {
					if computeSeq.Load() != mySeq {
						return
					}
					computing.Set(false)
					if err == nil {
						outputText.Set(res.Password)
					}
				})
			}(seq, k)
		})

		if initialRoute != "" {
			if initialRoute == "random" {
				r, err := crypto.GenerateRandomPassword(12, version.Peek())
				if err == nil {
					inputText.Set(r)
				}
			} else {
				inputText.Set(initialRoute)
			}
		}

		var inputField ui.Element

		renderDotItem := func(title, ariaLabel string, target crypto.CharSetVersion) {
			ui.ButtonBase().
				Label(ariaLabel).
				Style(dotItemStyle).
				OnClick(func() {
					switchVersion(target, true)
				}).
				Children(func() {
					ui.Box().Style(
						s.Width(6),
						s.Radius(1),
						s.Height(func() s.Length {
							if version.Get() == target {
								return s.Px(16)
							}
							return s.Px(6)
						}),
						s.Background(func() s.Color {
							if version.Get() == target {
								return matrixGreen
							}
							return matrixDim
						}),
						ui.Animate(&ui.Transition{Colors: true, Size: true, Animation: ui.Animation{Duration: 120 * time.Millisecond}}),
					)
					ui.Text(title).Style(
						s.Font("monospace"),
						s.FontSize(10),
						s.FontWeight(func() s.Weight {
							if version.Get() == target {
								return s.Bold
							}
							return s.Regular
						}),
						s.TextColor(func() s.Color {
							if version.Get() == target {
								return matrixGlowText
							}
							return matrixMuted
						}),
					)
				})
		}

		ui.Box().
			Style(viewportStyle).
			OnScroll(func(ev ui.ScrollEvent) bool {
				if ev.Momentum || math.Abs(float64(ev.DY)) < 4 {
					return true
				}
				now := time.Now()
				if !lastScrollSwitch.IsZero() && now.Sub(lastScrollSwitch) < 180*time.Millisecond {
					return true
				}
				if ev.DY > 0 {
					lastScrollSwitch = now
					switchVersion(crypto.VersionNew, true)
				} else if ev.DY < 0 {
					lastScrollSwitch = now
					switchVersion(crypto.VersionOld, true)
				}
				return true
			}).
			Children(func() {
				// Left dot sidebar for switching Old / New versions
				ui.Column().Style(leftSidebarWrapStyle).Children(func() {
					ui.Column().Style(leftSidebarRailStyle).Children(func() {
						renderDotItem("旧版", "切换旧版", crypto.VersionOld)
						renderDotItem("新版", "切换新版", crypto.VersionNew)
					})
				})

				ui.Column().Style(pageStyle).Children(func() {
					ui.Column().Style(workspaceStyle).Children(func() {
						// Flat ASCII header (no card wrapper)
						ui.Row().Style(headerRow).Children(func() {
							ui.Text("> EPASSWORD").Style(titleStyle)

							ui.ButtonBase().
								Label("切换个人暗盐设置").
								Style(s.Dynamic(func() s.Attr {
									if activeSalt.Get() != "" {
										return badgeSalted
									}
									return badgeBase
								})).
								OnClick(func() {
									open := !saltPanelOpen.Peek()
									if open {
										saltDraft.Set(activeSalt.Peek())
									}
									saltPanelOpen.Set(open)
								}).
								Children(func() {
									ui.Text(func() string {
										if activeSalt.Get() != "" {
											return "[● 已加盐]"
										}
										return "[○ 未加盐]"
									})
								})
						})

						// Collapsible Salt Config Block (always remembered; left 清空, right 保存)
						ui.Show(saltPanelOpen.Get, func() {
							ui.Column().Style(saltPanelStyle).Children(func() {
								ui.Text("+--[ SALT_CONFIG ]------------------------------------+").Style(matrixRuleStyle)

								ui.Row().Style(asciiInputRow).Children(func() {
									ui.Text("#").Style(promptGlyphStyle)
									ui.TextInputBase(saltDraft).
										Password(func() bool { return !showSalt.Get() }).
										Placeholder("输入个人暗盐（留空即未加盐）").
										OnSubmit(saveSalt).
										Label("个人暗盐").
										Style(bareInputStyle)

									ui.ButtonBase().
										Label("切换暗盐可见性").
										Style(asciiCmdBtn).
										OnClick(func() {
											showSalt.Set(!showSalt.Peek())
										}).
										Children(func() {
											ui.Text(func() string {
												if showSalt.Get() {
													return "[隐藏]"
												}
												return "[显示]"
											})
										})
								})

								ui.Row().Style(s.Gap(8)).Children(func() {
									ui.ButtonBase().
										Label("清空").
										Style(asciiClearActionBtn).
										OnClick(clearSalt).
										Children(func() { ui.Text("[ 清空 ]") })
									ui.ButtonBase().
										Label("保存").
										Style(asciiSaveActionBtn).
										OnClick(saveSalt).
										Children(func() { ui.Text("[ 保存 ]") })
								})

								ui.Text("> 默认记住本机；保存或点击徽标即可关闭").Style(hintStyle)
							})
						})

						// ASCII Matrix Operation Area (no card style)
						ui.Column().Style(matrixPanelStyle).Children(func() {
							// [01] Input block
							ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
								ui.Text("[01] INPUT").Style(sectionTagStyle)
								ui.Row().Style(asciiInputRow).Children(func() {
									ui.Text(">").Style(promptGlyphStyle)
									ui.TextInputBase(inputText).
										Placeholder("输入...").
										OnSubmit(copyOutput).
										Ref(&inputField).
										Label("INPUT").
										Style(bareInputStyle)

									ui.ButtonBase().
										Label("生成随机密码").
										Style(asciiCmdBtn).
										OnClick(func() {
											generateRandom(true)
										}).
										Children(func() {
											ui.Text("[随机]")
										})

									ui.ButtonBase().
										Label("清空输入").
										Style(asciiCmdBtn).
										OnClick(func() {
											clearInput()
											inputField.Focus()
										}).
										Children(func() {
											ui.Text("[清空]")
										})
								})
							})

							// [02] Output block
							ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
								ui.Row().Style(labelRowStyle).Children(func() {
									ui.Text("[02] OUTPUT").Style(sectionTagStyle)
									ui.Text(func() string {
										if version.Get() == crypto.VersionNew {
											return "[新版: A-Z a-z 0-9 !@#$]"
										}
										return "[旧版: 全符号]"
									}).Style(versionMetaStyle)
								})

								ui.Row().Style(asciiInputRow).Children(func() {
									ui.Text("$").Style(promptGlyphStyle)
									ui.TextInputBase(outputText).
										ReadOnly(true).
										Placeholder(func() string {
											if computing.Get() {
												return "COMPUTING..."
											}
											return "AWAITING_INPUT"
										}).
										Label("生成密码结果").
										Style(bareInputStyle, s.TextColor(matrixGlowText))

									ui.ButtonBase().
										Label("复制密码").
										Style(s.Dynamic(func() s.Attr {
											if copiedFeedback.Get() {
												return matrixCopiedBtnStyle
											}
											return matrixCopyBtnStyle
										})).
										OnClick(copyOutput).
										Children(func() {
											ui.Text(func() string {
												if copiedFeedback.Get() {
													return "[ 已复制 ]"
												}
												return "[ 复制 ]"
											})
										})
								})
							})
						})
					})
				})
			})
	}
}
