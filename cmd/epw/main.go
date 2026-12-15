package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/yanyaoli/epassword/internal/config"
	"github.com/yanyaoli/epassword/internal/crypto"
	"golang.org/x/term"
)

func printHelp(w io.Writer) {
	fmt.Fprint(w, `epw - E-PASSWORD 轻量本地 CLI (与网页版 v1/v2 100% 互通)

用法:
  epw <平台名称> [选项]        生成密码并自动复制到剪贴板
  epw --random [选项]          生成密码学安全随机密码并复制
  epw salt set [暗盐]          设置个人暗盐（留空则隐藏输入，启用 v2）
  epw salt clear               清除个人暗盐（恢复 v1 兼容模式）
  epw salt status              查看当前暗盐状态与配置文件路径

选项:
  --v1, --no-salt              临时强制使用 v1 (SHA-256)，忽略已保存暗盐
  --salt <暗盐>                临时指定本次使用的个人暗盐
  --new                        使用新版字符集（仅保留常用符号 !@#$）
  --no-copy                    仅输出到终端，不写入剪贴板
  -q, --quiet                  仅输出纯密码（便于脚本管道调用）
  -h, --help                   显示帮助信息
`)
}

func promptHiddenSalt(prompt string) (string, error) {
	fmt.Fprint(os.Stderr, prompt)
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		bytes, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		return string(bytes), nil
	}

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func handleSaltCommand(args []string, stdout, stderr io.Writer, saltPath string) int {
	sub := "status"
	if len(args) > 1 {
		sub = args[1]
	}

	switch sub {
	case "set":
		var salt string
		if len(args) > 2 {
			salt = args[2]
		} else {
			var err error
			salt, err = promptHiddenSalt("请输入个人暗盐（输入不会显示，留空则清除）: ")
			if err != nil {
				fmt.Fprintf(stderr, "读取输入失败: %v\n", err)
				return 1
			}
		}

		trimmed := strings.TrimSpace(salt)
		if trimmed == "" {
			if _, err := config.ClearSaltAt(saltPath); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			fmt.Fprintln(stdout, "已清除个人暗盐，当前模式: v1 (SHA-256)")
			return 0
		}

		if err := config.SaveSaltTo(saltPath, trimmed); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "已保存个人暗盐，当前模式: v2 (PBKDF2-HMAC-SHA512)")
		fmt.Fprintf(stdout, "保存位置: %s\n", saltPath)
		return 0

	case "clear":
		removed, err := config.ClearSaltAt(saltPath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if removed {
			fmt.Fprintln(stdout, "已清除个人暗盐，当前模式: v1 (SHA-256)")
		} else {
			fmt.Fprintln(stdout, "当前未设置个人暗盐（已是 v1 模式）")
		}
		return 0

	case "status":
		_, ok, err := config.LoadSavedSaltFrom(saltPath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if ok {
			fmt.Fprintln(stdout, "状态: 已启用个人暗盐 · v2 (PBKDF2-HMAC-SHA512)")
			fmt.Fprintf(stdout, "位置: %s\n", saltPath)
		} else {
			fmt.Fprintln(stdout, "状态: 未设置个人暗盐 · v1 (SHA-256)")
			fmt.Fprintf(stdout, "位置: %s (未创建)\n", saltPath)
		}
		return 0

	default:
		fmt.Fprintf(stderr, "未知子命令: salt %s（支持 set / clear / status）\n", sub)
		return 1
	}
}

type cliDeps struct {
	saltPath  string
	copyClip  func(string) error
	stdout    io.Writer
	stderr    io.Writer
}

func run(args []string, deps cliDeps) int {
	if len(args) == 0 {
		printHelp(deps.stdout)
		return 0
	}
	for _, a := range args {
		if a == "-h" || a == "--help" {
			printHelp(deps.stdout)
			return 0
		}
	}

	if args[0] == "salt" {
		return handleSaltCommand(args, deps.stdout, deps.stderr, deps.saltPath)
	}

	version := crypto.VersionOld
	forceV1 := false
	hasExplicitSalt := false
	explicitSalt := ""
	noCopy := false
	quiet := false
	randomMode := false
	var positional []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--new":
			version = crypto.VersionNew
		case "--v1", "--no-salt":
			forceV1 = true
		case "--no-copy":
			noCopy = true
		case "-q", "--quiet":
			quiet = true
		case "-r", "--random":
			randomMode = true
		case "--salt":
			if i+1 >= len(args) {
				fmt.Fprintln(deps.stderr, "参数 --salt 缺少值")
				return 1
			}
			i++
			explicitSalt = args[i]
			hasExplicitSalt = true
		default:
			positional = append(positional, args[i])
		}
	}

	effectiveSalt := ""
	if !forceV1 {
		if hasExplicitSalt {
			effectiveSalt = explicitSalt
		} else {
			saved, ok, err := config.LoadSavedSaltFrom(deps.saltPath)
			if err != nil {
				fmt.Fprintln(deps.stderr, err)
				return 1
			}
			if ok {
				effectiveSalt = saved
			}
		}
	}

	var input string
	if randomMode {
		r, err := crypto.GenerateRandomPassword(12, version)
		if err != nil {
			fmt.Fprintln(deps.stderr, err)
			return 1
		}
		input = r
	} else {
		input = strings.TrimSpace(strings.Join(positional, " "))
		if input == "" {
			fmt.Fprintln(deps.stderr, "请提供平台名称，例如: epw github（使用 epw --help 查看帮助）")
			return 1
		}
	}

	res, err := crypto.EncryptPassword(input, crypto.EncryptOptions{
		Version:      version,
		PersonalSalt: effectiveSalt,
	})
	if err != nil {
		fmt.Fprintln(deps.stderr, err)
		return 1
	}

	copied := false
	if !noCopy && deps.copyClip != nil {
		if err := deps.copyClip(res.Password); err != nil {
			if !quiet {
				fmt.Fprintf(deps.stderr, "提示: 剪贴板复制失败 (%v)\n", err)
			}
		} else {
			copied = true
		}
	}

	if quiet {
		fmt.Fprintln(deps.stdout, res.Password)
	} else if copied {
		fmt.Fprintf(deps.stdout, "%s  [%s · 已复制]\n", res.Password, res.Mode)
	} else {
		fmt.Fprintf(deps.stdout, "%s  [%s]\n", res.Password, res.Mode)
	}

	return 0
}

func main() {
	saltPath, err := config.SaltFilePath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	code := run(os.Args[1:], cliDeps{
		saltPath: saltPath,
		copyClip: clipboard.WriteAll,
		stdout:   os.Stdout,
		stderr:   os.Stderr,
	})
	os.Exit(code)
}
