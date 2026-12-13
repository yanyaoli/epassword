mod config;
mod crypto;

use std::env;
use std::process;

use arboard::Clipboard;
use crypto::{encrypt_password, generate_random_password, CharSetVersion};

fn print_help() {
    println!(
        "\
epw - E-PASSWORD 轻量本地 CLI (与网页版 v1/v2 100% 互通)

用法:
  epw <平台名称> [选项]        生成密码并自动复制到剪贴板
  epw --random [选项]          生成密码学安全随机密码并复制
  epw salt set [暗盐]          设置个人暗盐（留空则隐藏输入，启用 v2）
  epw salt clear               清除个人暗盐（恢复 v1 兼容模式）
  epw salt status              查看当前暗盐状态与配置文件路径

选项:
  --v1, --no-salt              临时强制使用 v1 (SHA-256)，忽略已保存暗盐
  --salt <暗盐>                临时指定本次使用的个人暗盐
  --new                        使用简化字符集（仅字母、数字和下划线 _）
  --no-copy                    仅输出到终端，不写入剪贴板
  -q, --quiet                  仅输出纯密码（便于脚本管道调用）
  -h, --help                   显示帮助信息
"
    );
}

fn copy_to_clipboard(text: &str) -> Result<(), String> {
    let mut clipboard = Clipboard::new().map_err(|e| format!("Clipboard unavailable: {e}"))?;
    clipboard
        .set_text(text.to_string())
        .map_err(|e| format!("Failed to copy to clipboard: {e}"))
}

fn handle_salt_command(args: &[String]) -> i32 {
    let sub = args.get(1).map(String::as_str).unwrap_or("status");
    match sub {
        "set" => {
            let salt = if let Some(inline) = args.get(2) {
                inline.clone()
            } else {
                match rpassword::prompt_password("请输入个人暗盐（输入不会显示，留空则清除）: ") {
                    Ok(s) => s,
                    Err(e) => {
                        eprintln!("读取输入失败: {e}");
                        return 1;
                    }
                }
            };

            let trimmed = salt.trim();
            if trimmed.is_empty() {
                match config::clear_salt() {
                    Ok(_) => {
                        println!("已清除个人暗盐，当前模式: v1 (SHA-256)");
                        0
                    }
                    Err(e) => {
                        eprintln!("{e}");
                        1
                    }
                }
            } else {
                match config::save_salt(trimmed) {
                    Ok(path) => {
                        println!("已保存个人暗盐，当前模式: v2 (PBKDF2-HMAC-SHA512)");
                        println!("保存位置: {}", path.display());
                        0
                    }
                    Err(e) => {
                        eprintln!("{e}");
                        1
                    }
                }
            }
        }
        "clear" => match config::clear_salt() {
            Ok(removed) => {
                if removed {
                    println!("已清除个人暗盐，当前模式: v1 (SHA-256)");
                } else {
                    println!("当前未设置个人暗盐（已是 v1 模式）");
                }
                0
            }
            Err(e) => {
                eprintln!("{e}");
                1
            }
        },
        "status" => {
            let path_str = config::salt_file_path()
                .map(|p| p.display().to_string())
                .unwrap_or_else(|_| "(unknown)".to_string());
            match config::load_saved_salt() {
                Ok(Some(_)) => {
                    println!("状态: 已启用个人暗盐 · v2 (PBKDF2-HMAC-SHA512)");
                    println!("位置: {path_str}");
                    0
                }
                Ok(None) => {
                    println!("状态: 未设置个人暗盐 · v1 (SHA-256)");
                    println!("位置: {path_str} (未创建)");
                    0
                }
                Err(e) => {
                    eprintln!("{e}");
                    1
                }
            }
        }
        _ => {
            eprintln!("未知子命令: salt {sub}（支持 set / clear / status）");
            1
        }
    }
}

fn run() -> i32 {
    let args: Vec<String> = env::args().skip(1).collect();
    if args.is_empty() || args.iter().any(|a| a == "-h" || a == "--help") {
        print_help();
        return 0;
    }

    if args[0] == "salt" {
        return handle_salt_command(&args);
    }

    let mut version = CharSetVersion::Old;
    let mut force_v1 = false;
    let mut explicit_salt: Option<String> = None;
    let mut no_copy = false;
    let mut quiet = false;
    let mut random_mode = false;
    let mut positional: Vec<String> = Vec::new();

    let mut i = 0;
    while i < args.len() {
        match args[i].as_str() {
            "--new" => version = CharSetVersion::New,
            "--v1" | "--no-salt" => force_v1 = true,
            "--no-copy" => no_copy = true,
            "-q" | "--quiet" => quiet = true,
            "-r" | "--random" => random_mode = true,
            "--salt" => {
                if let Some(val) = args.get(i + 1) {
                    explicit_salt = Some(val.clone());
                    i += 1;
                } else {
                    eprintln!("参数 --salt 缺少值");
                    return 1;
                }
            }
            other => positional.push(other.to_string()),
        }
        i += 1;
    }

    let effective_salt = if force_v1 {
        None
    } else if explicit_salt.is_some() {
        explicit_salt
    } else {
        match config::load_saved_salt() {
            Ok(s) => s,
            Err(e) => {
                eprintln!("{e}");
                return 1;
            }
        }
    };

    let input = if random_mode {
        match generate_random_password(12, version) {
            Ok(r) => r,
            Err(e) => {
                eprintln!("{e}");
                return 1;
            }
        }
    } else {
        let joined = positional.join(" ").trim().to_string();
        if joined.is_empty() {
            eprintln!("请提供平台名称，例如: epw github（使用 epw --help 查看帮助）");
            return 1;
        }
        joined
    };

    let result = encrypt_password(&input, version, effective_salt.as_deref());

    let copied = if no_copy {
        false
    } else {
        match copy_to_clipboard(&result.password) {
            Ok(()) => true,
            Err(e) => {
                if !quiet {
                    eprintln!("提示: 剪贴板复制失败 ({e})");
                }
                false
            }
        }
    };

    if quiet {
        println!("{}", result.password);
    } else if copied {
        println!("{}  [{} · 已复制]", result.password, result.mode.label());
    } else {
        println!("{}  [{}]", result.password, result.mode.label());
    }

    0
}

fn main() {
    process::exit(run());
}
