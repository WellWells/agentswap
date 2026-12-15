package ui

import (
	"fmt"
	"strings"
	"time"
)

type Lang int

const (
	En Lang = iota
	ZhTW
	ZhCN
)

var Langs = []Lang{En, ZhTW, ZhCN}

var langInfo = [...]struct{ code, alias, name string }{
	En:   {"en", "", "English"},
	ZhTW: {"zh-TW", "zht", "正體中文"},
	ZhCN: {"zh-CN", "zhc", "简体中文"},
}

func (l Lang) Code() string  { return langInfo[l].code }
func (l Lang) Alias() string { return langInfo[l].alias }
func (l Lang) Name() string  { return langInfo[l].name }

func (l Lang) Codes() string {
	if l.Alias() == "" {
		return l.Code()
	}
	return l.Code() + "/" + l.Alias()
}

func ParseLang(s string) (Lang, bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), "_", "-")
	for _, l := range Langs {
		if strings.EqualFold(s, l.Code()) || (l.Alias() != "" && strings.EqualFold(s, l.Alias())) {
			return l, true
		}
	}
	return En, false
}

func LookupLang(s string) (Lang, bool) {
	if l, ok := ParseLang(s); ok {
		return l, true
	}
	s = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "_", "-"))
	is := func(base string) bool {
		return s == base || strings.HasPrefix(s, base+"-") || strings.HasPrefix(s, base+".") || strings.HasPrefix(s, base+"@")
	}
	switch {
	case is("en"):
		return En, true
	case is("zh-cn"), is("zh-sg"), is("zh-hans"):
		return ZhCN, true
	case is("zh"):
		return ZhTW, true
	}
	return En, false
}

func DetectLang(getenv func(string) string, system func() []string) Lang {
	for _, k := range []string{"AGENTSWAP_LANG", "LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		for _, v := range strings.Split(getenv(k), ":") {
			if v == "" || v == "C" || v == "POSIX" || strings.HasPrefix(v, "C.") {
				continue
			}
			if l, ok := LookupLang(v); ok {
				return l
			}
		}
	}
	if system != nil {
		for _, v := range system() {
			if l, ok := LookupLang(v); ok {
				return l
			}
		}
	}
	return En
}

var messages = map[string][3]string{
	"pendingOwner":                     {"Identity verification pending", "帳號身分待確認", "账号身份待确认"},
	"lastSeen":                         {"last seen", "上次使用", "上次使用"},
	"staleReading":                     {"Stale reading", "讀值已過期", "读数已过期"},
	"repairActive":                     {"Switch to another account before restoring this saved login.", "請先切到另一個帳號，再還原這筆已存登入。", "请先切换到另一账号，再恢复该登录。"},
	"usageReason_network":              {"Network unavailable", "網路無法連線", "网络无法连接"},
	"statusFlags":                      {"status [--json] [--cached] [--model NAME]    Usage, cache-only readings or model-aware recommendations\nProvider commands also accept list --json and status [account].", "status [--json] [--cached] [--model 名稱]    額度、只讀快取或指定模型的建議\n各服務指令也支援 list --json 和 status [帳號]。", "status [--json] [--cached] [--model 名称]    额度、只读缓存或指定模型的建议\n各服务命令也支持 list --json 和 status [账号]。"},
	"sessionHelp":                      {"%[1]s run [account] [-- args...]    Start Claude in an isolated terminal profile\n%[1]s map [account [directory]]    Bind a directory or list bindings\n%[1]s unmap [directory]            Remove a directory binding", "%[1]s run [帳號] [-- 參數...]    在此終端用獨立設定啟動 Claude\n%[1]s map [帳號 [目錄]]          指定目錄帳號或列出對應\n%[1]s unmap [目錄]               移除目錄對應", "%[1]s run [账号] [-- 参数...]    在此终端用独立配置启动 Claude\n%[1]s map [账号 [目录]]          指定目录账号或列出映射\n%[1]s unmap [目录]               移除目录映射"},
	"updatedAccount":                   {"Updated existing account %s", "已更新原有帳號 %s", "已更新现有账号 %s"},
	"unexpectedArgument":               {"Unexpected argument %q", "多餘的參數 %q", "多余的参数 %q"},
	"liveWarning":                      {"%s could not verify the current login (%s). Showing the last known account.", "%s 無法確認目前登入（%s），畫面顯示上次記錄的帳號。", "%s 无法确认当前登录（%s），显示上次记录的账号。"},
	"cacheAge":                         {"Cached · %s", "快取・%s", "缓存・%s"},
	"retryAt":                          {"Retry after %s", "%s 後可再查", "%s 后可再查"},
	"usageReason_rate_limited":         {"Usage checks rate limited", "用量查詢受限", "用量查询受限"},
	"usageReason_login_expired":        {"Sign in again", "需要重新登入", "需要重新登录"},
	"usageReason_login_cleared":        {"Claude Code cleared this login; sign in again with /login", "Claude Code 已清除這個登入，請用 /login 重新登入", "Claude Code 已清除该登录，请用 /login 重新登录"},
	"usageReason_unavailable":          {"Usage check failed", "用量查詢失敗", "用量查询失败"},
	"usageReason_timeout":              {"Usage check timed out", "用量查詢逾時", "用量查询超时"},
	"usageReason_active_token_expired": {"Active session needs to renew its login", "使用中的工作階段需要更新登入", "使用中的会话需要更新登录"},
	"usageReason_not_available":        {"Usage unavailable", "無用量資料", "无用量数据"},
	"usageReason_identity_unverified":  {"Login ownership unverified", "登入身分未確認", "登录身份未确认"},
	"usageReason_identity_mismatch":    {"Account mismatch", "帳號不符", "账号不符"},
	"usageReason_stale_login":          {"Older login detected", "偵測到舊登入", "检测到旧登录"},
	"usageReason_no_cache":             {"No saved reading", "還沒有快取讀值", "尚无缓存读数"},
	"repairHelp":                       {"%s repair <account> <export>    Recover one saved login from an agentswap export", "%s repair <帳號> <匯出檔>    從 agentswap 匯出檔修復一個已存登入", "%s repair <账号> <导出文件>    从 agentswap 导出文件修复一个已存登录"},
	"repairMatch":                      {"The export must contain exactly one matching account.", "匯出檔必須含有一筆且只有一筆相符的帳號。", "导出文件必须包含且仅包含一个匹配账号。"},
	"repairedAccount":                  {"Recovered the saved login for %s", "已修復 %s 的已存登入", "已修复 %s 的已存登录"},
	"active":                           {"● active", "● 使用中", "● 使用中"},
	"suggest":                          {"★ suggested: %s", "★ 建議：%s", "★ 建议：%s"},
	"unsaved":                          {"not saved, run `%s`", "尚未儲存，請執行 `%s`", "尚未保存，请运行 `%s`"},
	"week":                             {"Used (week)", "本週已用", "本周已用"},
	"limitDays":                        {"Used (%dd)", "%d 天已用", "%d 天已用"},
	"limitHours":                       {"Used (%dh)", "%d 小時已用", "%d 小时已用"},
	"limitMinutes":                     {"Used (%dm)", "%d 分鐘已用", "%d 分钟已用"},
	"fallback":                         {"From local session log · %s", "依本機 session 紀錄・%s", "根据本机 session 记录・%s"},
	"zoneNote":                         {"Times show when each limit resets (%s)", "時間為各額度的重置時間（%s）", "时间为各额度的重置时间（%s）"},
	"missingNote":                      {"— means no data for that limit", "— 表示沒有該欄資料", "— 表示没有该栏数据"},
	"loginExpired":                     {"Login expired, log in to this account again", "登入已失效，請重新登入此帳號", "登录已失效，请重新登录此账号"},
	"noUsage":                          {"No usage data for API key logins", "API key 登入沒有用量資料", "API key 登录没有用量数据"},
	"unavailable":                      {"Usage unavailable (%s)", "無法取得用量（%s）", "无法获取用量（%s）"},
	"noData":                           {"No usage data", "沒有用量資料", "没有用量数据"},
	"windowModel":                      {"%s (%s)", "%s（%s）", "%s（%s）"},
	"justNow":                          {"just now", "剛剛", "刚刚"},
	"agoMinutes":                       {"%dm ago", "%d 分鐘前", "%d 分钟前"},
	"agoHours":                         {"%dh ago", "%d 小時前", "%d 小时前"},
	"agoDays":                          {"%dd ago", "%d 天前", "%d 天前"},

	"listTitle":  {"%s accounts", "%s 帳號", "%s 账号"},
	"colNumber":  {"#", "編號", "编号"},
	"colStatus":  {"Status", "狀態", "状态"},
	"colAccount": {"Account", "帳號", "账号"},
	"colPlan":    {"Plan", "方案", "套餐"},
	"colSwitch":  {"Switch with", "切換指令", "切换命令"},
	"listHelp": {"Switch with `%[1]s <number>`. Numbers follow the order accounts were added and shift up when one is removed.\nYou can also use an alias or email (`%[1]s <alias|email>`); `%[1]s -` switches back to the previous account.",
		"切換帳號：`%[1]s <編號>`。編號依加入順序排列，移除帳號後，後面的編號會往前遞補。\n也可以用別名或 email 切換（`%[1]s <別名|email>`）；`%[1]s -` 切回上一個帳號。", "切换账号：`%[1]s <编号>`。编号按添加顺序排列，删除账号后，后面的编号会依次前移。\n也可以用别名或 email 切换（`%[1]s <别名|email>`）；`%[1]s -` 切回上一个账号。"},
	"listAddMore": {"To add another account, run `%[1]s login`.", "要加入其他帳號，請執行 `%[1]s login`。", "要添加其他账号，请运行 `%[1]s login`。"},
	"usageHint":   {"Switch with `%[1]s <number>`; run `%[1]s list` to see which number is which account.", "切換帳號：`%[1]s <編號>`；執行 `%[1]s list` 查看編號對應的帳號。", "切换账号：`%[1]s <编号>`；运行 `%[1]s list` 查看编号对应的账号。"},

	"saved":                 {"Saved %s", "已儲存 %s", "已保存 %s"},
	"chooseLogin":           {"Choose an agent to sign in to (Enter to cancel).", "選擇要登入的工具，直接按 Enter 可取消。", "选择要登录的工具，直接按 Enter 可取消。"},
	"loginProviderRequired": {"Specify an agent, for example `agentswap login codex`.", "請指定要登入的工具，例如 `agentswap login codex`。", "请指定要登录的工具，例如 `agentswap login codex`。"},
	"loginArgs":             {"Use `%s login [alias]` with at most one alias.", "用法為 `%s login [別名]`，最多只能指定一個別名。", "用法为 `%s login [别名]`，最多只能指定一个别名。"},
	"codexLoginWarning":     {"Running `codex login`, `codex logout`, or `/logout` in your usual Codex profile can revoke the current ChatGPT session's refresh token, including saved copies. If it expires, run `%[1]s login` for that account. API keys remain valid.", "直接在平常的設定下執行 `codex login`、`codex logout` 或在 Codex 內輸入 `/logout`，可能撤銷目前 ChatGPT 登入的更新權杖（refresh token），已儲存的同一份也會失效。失效時請用 `%[1]s login` 重新登入該帳號。API key 仍然有效。", "直接在平时的配置下运行 `codex login`、`codex logout` 或在 Codex 中输入 `/logout`，可能撤销当前 ChatGPT 登录的刷新令牌（refresh token），已保存的同一份也会失效。失效时请用 `%[1]s login` 重新登录该账号。API key 仍然有效。"},
	"agyLoginTerminal":      {"Run this command in an interactive terminal to sign in with agy.", "請在互動式終端機執行這個指令，以便在 agy 裡登入。", "请在交互式终端运行这个命令，以便在 agy 中登录。"},

	"agyLoginChanged": {"The agy login changed during backup. Run login again.", "備份期間 agy 的登入已變更，請重新執行登入指令。", "备份期间 agy 的登录已变更，请重新运行登录命令。"},
	"agyLoginStart":   {"Sign in to the new account in agy, then press Ctrl+D to save it and return.", "請在 agy 登入新帳號，完成後按 Ctrl+D 返回並儲存。", "请在 agy 登录新账号，完成后按 Ctrl+D 返回并保存。"},

	"agyLoginUnchanged":      {"agy exited with the original account still active. No new account was saved.", "agy 結束時仍在使用原帳號，沒有儲存新帳號。", "agy 退出时仍在使用原账号，没有保存新账号。"},
	"loginStart":             {"Signing in from a temporary folder; the account that is signed in now stays valid.", "在暫存資料夾中登入，目前登入中的帳號不會被撤銷。", "在临时文件夹中登录，当前登录的账号不会被撤销。"},
	"loginNoAuth":            {"login finished but produced no credentials; nothing saved", "登入結束但沒有產生憑證（no credentials），沒有儲存任何帳號", "登录结束但没有生成凭证（no credentials），没有保存任何账号"},
	"loginSaved":             {"Saved %[1]s as #%[2]d. Switch with `%[3]s %[2]d`.", "已儲存 %[1]s，編號 %[2]d。切換：`%[3]s %[2]d`", "已保存 %[1]s，编号 %[2]d。切换：`%[3]s %[2]d`"},
	"restarted":              {"Restarted the Codex app-server daemon.", "已重新啟動 Codex app-server daemon。", "已重启 Codex app-server daemon。"},
	"restartFailed":          {"Could not restart the Codex app-server daemon (%v); run `%s` yourself.", "無法重新啟動 Codex app-server daemon（%v），請自行執行 `%s`。", "无法重启 Codex app-server daemon（%v），请自行运行 `%s`。"},
	"noExec":                 {"cannot run external commands here", "無法在這裡執行外部指令", "无法在这里运行外部命令"},
	"removed":                {"Removed %s", "已移除 %s", "已移除 %s"},
	"already":                {"Already using %s", "已經在使用 %s", "已经在使用 %s"},
	"switched":               {"Switched to %s", "已切換到 %s", "已切换到 %s"},
	"hintCodex":              {"Restart Codex CLI sessions, the IDE extension and the desktop app if they are open; they keep using the old account until restarted.", "請重新啟動 Codex 已開啟的 CLI、IDE 擴充功能與桌面版，重啟前它們仍使用舊帳號。", "请重启已打开的 Codex CLI、IDE 扩展和桌面版，重启前它们仍使用旧账号。"},
	"emptyProvider":          {"No saved %[1]s accounts. Run `%[3]s add` to save the account signed in now, or `%[3]s login` to sign in to another one.", "尚未儲存任何 %[1]s 帳號。執行 `%[3]s add` 儲存目前登入的帳號，或執行 `%[3]s login` 登入其他帳號。", "尚未保存任何 %[1]s 账号。运行 `%[3]s add` 保存当前登录的账号，或运行 `%[3]s login` 登录其他账号。"},
	"version":                {"agentswap %s\n\n  Source  https://github.com/WellWells/agentswap\n  Author  WellsTsai · https://wellstsai.com\n", "agentswap %s\n\n  原始碼  https://github.com/WellWells/agentswap\n  作者    WellsTsai · https://wellstsai.com\n", "agentswap %s\n\n  源代码  https://github.com/WellWells/agentswap\n  作者    WellsTsai · https://wellstsai.com\n"},
	"emptyAll":               {"No saved accounts yet. Run `agentswap login` to sign in, or use `cxswap add`, `ccswap add` or `agswap add` to save a current login.", "目前沒有任何已儲存的帳號。請執行 `agentswap login` 登入，或用 `cxswap add`、`ccswap add`、`agswap add` 儲存目前的登入。", "目前没有任何已保存的账号。请运行 `agentswap login` 登录，或用 `cxswap add`、`ccswap add`、`agswap add` 保存当前的登录。"},
	"emptyAntigravity":       {"No saved Antigravity accounts. Run `%[3]s add` to save the account signed in now, or `%[3]s login` to sign in to another one.", "尚未儲存任何 Antigravity 帳號。執行 `%[3]s add` 儲存目前登入的帳號，或執行 `%[3]s login` 登入其他帳號。", "尚未保存任何 Antigravity 账号。运行 `%[3]s add` 保存当前登录的账号，或运行 `%[3]s login` 登录其他账号。"},
	"hintAntigravity":        {"The next agy you start uses the new account.", "之後啟動的 agy 就會使用新帳號。", "之后启动的 agy 就会使用新账号。"},
	"agyRunning":             {"agy is still running and would write the old account back; close it, or add --yes to close it for you", "agy 仍在執行，會把舊帳號寫回去；請先關閉，或加上 --yes 由程式代為結束", "agy 仍在运行，会把旧账号写回去；请先关闭，或加上 --yes 由程序代为结束"},
	"procsFound":             {"These %s processes are running:", "下列 %s 程序正在執行：", "以下 %s 进程正在运行："},
	"procsAsk":               {"End them now? Unsaved work in them will be lost. [y/N] ", "要現在結束它們嗎？其中未儲存的工作會遺失。[y/N] ", "要现在结束它们吗？其中未保存的工作会丢失。[y/N] "},
	"procsStopped":           {"Ended %d process(es).", "已結束 %d 個程序。", "已结束 %d 个进程。"},
	"procsKept":              {"Left them running; they keep using the old account until restarted (add --yes to close them).", "保留執行；它們重新啟動前仍會使用舊帳號（加上 --yes 可自動結束）。", "保留运行；它们重启前仍会使用旧账号（加上 --yes 可自动结束）。"},
	"procsCancelled":         {"switch cancelled: a running %[1]s writes the old account back; close it, or run `%[2]s %[3]s --yes` to close it for you", "已取消切換：執行中的 %[1]s 會把舊帳號寫回去；請先關閉，或執行 `%[2]s %[3]s --yes` 由程式代為結束", "已取消切换：运行中的 %[1]s 会把旧账号写回去；请先关闭，或运行 `%[2]s %[3]s --yes` 由程序代为结束"},
	"agyUnsupported":         {"this agy login has no refresh token or Google account email; sign in to agy again", "這個 agy 登入沒有 refresh token 或 Google 帳號 email，請重新登入 agy", "这个 agy 登录没有 refresh token 或 Google 账号 email，请重新登录 agy"},
	"emptyClaude":            {"No saved Claude Code accounts. Run `%[3]s add` to save the account signed in now, or `%[3]s login` to sign in to another one. Use `%[3]s import` to import existing accounts.", "尚未儲存任何 Claude Code 帳號。執行 `%[3]s add` 儲存目前登入的帳號，或執行 `%[3]s login` 登入其他帳號。要匯入既有帳號，請用 `%[3]s import`。", "尚未保存任何 Claude Code 账号。运行 `%[3]s add` 保存当前登录的账号，或运行 `%[3]s login` 登录其他账号。要导入已有账号，请用 `%[3]s import`。"},
	"unknownCommand":         {"unknown command %s", "不認識的指令 %s", "未知命令 %s"},
	"hintClaude":             {"Running Claude Code sessions pick up the new account on their next request (up to ~30s on macOS); restart them to refresh the account shown on screen.", "執行中的 Claude Code 會在下一次請求時改用新帳號（macOS 最多約 30 秒）；畫面上顯示的帳號要重新啟動才會更新。", "运行中的 Claude Code 会在下一次请求时改用新账号（macOS 最多约 30 秒）；界面上显示的账号需要重启才会更新。"},
	"importMenu":             {"Import accounts from:\n  1) cswap (claude-swap)  %s\nEnter a number (Enter to cancel): ", "從哪裡匯入帳號：\n  1) cswap（claude-swap）  %s\n請輸入編號（直接 Enter 取消）：", "从哪里导入账号：\n  1) cswap（claude-swap）  %s\n请输入编号（直接按 Enter 取消）："},
	"importNotFound":         {"(not found)", "（找不到）", "（未找到）"},
	"importCancelled":        {"Cancelled.", "已取消。", "已取消。"},
	"cswapMissing":           {"no cswap data found (looked in %s)", "找不到 cswap 的資料（找過 %s）", "未找到 cswap 的数据（已查找 %s）"},
	"imported":               {"Imported %s", "已匯入 %s", "已导入 %s"},
	"importSkipped":          {"Already saved, skipped: %s", "已存在，略過：%s", "已存在，跳过：%s"},
	"importFailed":           {"Not imported: %s (%s)", "未匯入：%s（%s）", "未导入：%s（%s）"},
	"importUpdated":          {"Replaced expired login: %s", "原登入已失效，已更新：%s", "原登录已失效，已更新：%s"},
	"importKeptValid":        {"Still signed in, kept: %s", "仍有效，保留：%s", "仍有效，保留：%s"},
	"importKeptUnknown":      {"Could not check, kept: %s (%s)", "無法確認是否有效，保留：%s（%s）", "无法确认是否有效，保留：%s（%s）"},
	"importUpdateUnverified": {"the login in the file could not be verified; run `agentswap status` on the computer it was exported from, then export again", "無法驗證匯出檔中的登入，請在匯出的那台電腦先執行 `agentswap status`，再重新匯出", "无法验证导出文件中的登录，请在导出的那台电脑先运行 `agentswap status`，再重新导出"},
	"importRestoredLive":     {"Signed back in on this computer: %s", "已恢復這台電腦的登入：%s", "已恢复这台电脑的登录：%s"},
	"importUpdateLive":       {"In use on this computer, not updated: %s (switch to another account first)", "使用中，未更新：%s（請先切到其他帳號）", "使用中，未更新：%s（请先切换到其他账号）"},
	"importAliasDropped":     {"Alias %q for %s is already taken; imported without it", "%[2]s 的別名 %[1]q 已被使用，改為不帶別名匯入", "%[2]s 的别名 %[1]q 已被占用，改为不带别名导入"},
	"cswapAfter":             {"Done. Stop using cswap from now on: both tools refresh the same tokens and would invalidate each other.\nOnce ccswap works for you, run `cswap purge` to remove the copies claude-swap kept in %s.", "完成。從現在起請不要再使用 cswap：兩個工具會刷新同一組 token，互相讓對方失效。\n確認 ccswap 正常後，請執行 `cswap purge` 移除 claude-swap 留在 %s 的副本。", "完成。从现在起请不要再使用 cswap：两个工具会刷新同一组 token，导致对方失效。\n确认 ccswap 正常后，请运行 `cswap purge` 移除 claude-swap 留在 %s 的副本。"},
	"cswapIncomplete":        {"%[1]d account(s) were not imported. Keep the files in %[2]s and keep using cswap for them; fix the errors above, then run `%[3]s import` again.", "有 %[1]d 個帳號沒有匯入。請保留 %[2]s 裡的檔案，這些帳號先繼續用 cswap；處理上面的錯誤後再執行 `%[3]s import`。", "有 %[1]d 个账号没有导入。请保留 %[2]s 里的文件，这些账号先继续用 cswap；处理上面的错误后再运行 `%[3]s import`。"},
	"claudeUnsupportedShort": {"API key / setup-token not supported yet", "尚未支援 API key／setup-token", "暂不支持 API key／setup-token"},
	"claudeUnsupported":      {"only Claude subscription logins are supported; API key and setup-token logins are not supported yet", "目前只支援 Claude 訂閱帳號登入，API key 與 setup-token 尚未支援", "目前只支持 Claude 订阅账号登录，暂不支持 API key 与 setup-token"},
	"claudeBusy":             {"Claude Code is updating its login; try again in a few seconds", "Claude Code 正在更新登入資料，請幾秒後再試", "Claude Code 正在更新登录数据，请几秒后再试"},
	"claudeWiped":            {"Claude Code cleared this login after its token was rejected; sign in again with `/login`", "這個登入的 token 已被拒絕，Claude Code 已清除登入資料，請用 `/login` 重新登入", "这个登录的 token 已被拒绝，Claude Code 已清除登录数据，请用 `/login` 重新登录"},
	"vaultKey":               {"cannot access the encryption key for saved accounts; unlock your keychain or keyring and try again (nothing was changed)", "無法取得已存帳號的加密金鑰；請先解鎖系統的鑰匙圈（Keychain／keyring）再試一次，已存資料沒有被更動", "无法获取已保存账号的加密密钥；请先解锁系统钥匙串（Keychain／keyring）再试一次，已保存的数据没有被改动"},
	"mismatch":               {"the signed-in token belongs to a different saved account than the profile shown (a running session may have rewritten it); restart Claude Code or sign in again, then retry", "目前登入的 token 屬於另一個已存帳號，和顯示的帳號資料不一致（可能是執行中的工作階段寫回了舊資料）；請重新啟動 Claude Code 或重新登入後再試", "当前登录的 token 属于另一个已保存账号，与显示的账号信息不一致（可能是运行中的会话写回了旧数据）；请重启 Claude Code 或重新登录后再试"},
	"vaultCorrupt":           {"saved account data cannot be decrypted by this user on this machine; sign in and `add` it again", "已存帳號無法在這台電腦、這個使用者下解密，請重新登入並 `add`", "已保存的账号无法在这台电脑、这个用户下解密，请重新登录并 `add`"},
	"notSupported":           {"%s: %s is not supported yet", "%s：尚未支援 %s", "%s：暂不支持 %s"},
	"unknownProvider":        {"agentswap: unknown provider %q (available: codex, claude, antigravity)", "agentswap：不認識的 provider %q（可用：codex、claude、antigravity）", "agentswap：未知的 provider %q（可用：codex、claude、antigravity）"},
	"needsArgs":              {"%s needs %d argument(s)", "%s 需要 %d 個參數", "%s 需要 %d 个参数"},
	"unknownFlag":            {"unknown flag %s", "不認識的參數 %s", "未知参数 %s"},
	"notFound":               {"no matching account: %s", "找不到符合的帳號：%s", "找不到匹配的账号：%s"},
	"noNumber":               {"no account #%s; run `%s list` to see the numbers", "沒有編號 %s 的帳號，請執行 `%s list` 查看編號", "没有编号 %s 的账号，请运行 `%s list` 查看编号"},
	"ambiguous":              {"%s matches more than one account; be more specific", "「%s」符合多個帳號，請輸入更完整的名稱", "“%s”匹配多个账号，请输入更完整的名称"},
	"noPrevious":             {"no previous account to switch back to", "沒有上一個帳號可以切回", "没有上一个账号可以切回"},
	"noLive":                 {"no live credentials found; log in first (run `%s`)", "找不到目前的登入資料，請先執行 `%s` 登入", "找不到当前的登录数据，请先运行 `%s` 登录"},
	"locked":                 {"another agentswap process is busy; try again", "另一個 agentswap 正在執行，請稍後再試", "另一个 agentswap 正在运行，请稍后再试"},
	"noExe":                  {"cannot locate the agentswap executable", "找不到 agentswap 執行檔的位置", "找不到 agentswap 可执行文件的位置"},
	"updateAvailable":        {"A new agentswap %s is available (current %s). Run `%s` to update.", "agentswap 有新版本 %s（目前 %s），執行 `%s` 更新。", "agentswap 有新版本 %s（当前 %s），运行 `%s` 更新。"},
	"upToDate":               {"agentswap %s is up to date", "agentswap %s 已是最新版", "agentswap %s 已是最新版本"},
	"updating":               {"Updating agentswap %s → %s…", "正在更新 agentswap %s → %s…", "正在更新 agentswap %s → %s…"},
	"updated":                {"Updated agentswap %s → %s", "已將 agentswap 從 %s 更新到 %s", "已将 agentswap 从 %s 更新到 %s"},
	"updateDev":              {"this build (%s) cannot update itself; reinstall with the install script or `go install github.com/WellWells/agentswap/cmd/agentswap@latest`", "此版本（%s）無法自動更新，請用安裝腳本或 `go install github.com/WellWells/agentswap/cmd/agentswap@latest` 重新安裝", "此版本（%s）无法自动更新，请用安装脚本或 `go install github.com/WellWells/agentswap/cmd/agentswap@latest` 重新安装"},
	"updateBrew":             {"agentswap was installed with Homebrew; run `brew upgrade agentswap`", "agentswap 是用 Homebrew 安裝的，請執行 `brew upgrade agentswap`", "agentswap 是用 Homebrew 安装的，请运行 `brew upgrade agentswap`"},
	"updateChecksum":         {"the download does not match checksums.txt; nothing was changed", "下載的檔案與 checksums.txt 不符，未做任何變更", "下载的文件与 checksums.txt 不符，未做任何更改"},
	"updateLinkFailed":       {"updated to %s, but recreating the command names failed (%v); run `agentswap link`", "已更新到 %s，但重建指令名稱失敗（%v），請執行 `agentswap link`", "已更新到 %s，但重建命令名称失败（%v），请运行 `agentswap link`"},
	"updatePerm":             {"no permission to write to %s; reinstall with the install script", "沒有寫入 %s 的權限，請用安裝腳本重新安裝", "没有写入 %s 的权限，请用安装脚本重新安装"},
	"linked":                 {"Linked %s in %s", "已在 %[2]s 建立 %[1]s", "已在 %[2]s 创建 %[1]s"},
	"unlinked":               {"Removed %s from %s", "已從 %[2]s 移除 %[1]s", "已从 %[2]s 移除 %[1]s"},
	"nothingLinked":          {"No command links to remove.", "沒有可移除的指令連結。", "没有可移除的命令链接。"},
	"langCurrent":            {"Language: %s (%s), %s", "介面語言：%s（%s），%s", "界面语言：%s（%s），%s"},
	"langFromEnv":            {"set by AGENTSWAP_LANG", "由 AGENTSWAP_LANG 指定", "由 AGENTSWAP_LANG 指定"},
	"langFromConfig":         {"set with `agentswap lang`", "由 `agentswap lang` 設定", "由 `agentswap lang` 设置"},
	"langFromSystem":         {"follows the system locale", "跟隨系統語系", "跟随系统语言"},
	"langHelp":               {"Change with `agentswap lang <number|code>`; `agentswap lang auto` follows the system locale again.", "變更：`agentswap lang <編號|代碼>`；`agentswap lang auto` 恢復跟隨系統語系。", "更改：`agentswap lang <编号|代码>`；`agentswap lang auto` 恢复跟随系统语言。"},
	"langSet":                {"Language set to %s (%s).", "介面語言已設為 %s（%s）。", "界面语言已设置为 %s（%s）。"},
	"langAuto":               {"Language follows the system locale again: %s (%s).", "介面語言恢復跟隨系統語系：%s（%s）。", "界面语言恢复跟随系统语言：%s（%s）。"},
	"langEnvOverride":        {"AGENTSWAP_LANG=%s is set and takes precedence; unset it for this setting to apply.", "目前設定了 AGENTSWAP_LANG=%s，它的優先順序較高；要套用這個設定，請先移除該環境變數。", "当前设置了 AGENTSWAP_LANG=%s，它的优先级更高；要使用此设置，请先删除该环境变量。"},
	"langUnknown":            {"unknown language %q; run `agentswap lang` to see the numbers and codes", "不認識的語言 %q，請執行 `agentswap lang` 查看編號與代碼", "未知的语言 %q，请运行 `agentswap lang` 查看编号和代码"},
	"exportExists":           {"%s already exists; choose another file name", "%s 已經存在，請換一個檔名", "%s 已存在，请换一个文件名"},
	"exportEmpty":            {"no saved accounts to export", "沒有可匯出的已存帳號", "没有可导出的已保存账号"},
	"exportedAccount":        {"Exported %[2]s (%[1]s)", "已匯出 %[2]s（%[1]s）", "已导出 %[2]s（%[1]s）"},
	"exported":               {"Wrote %d account(s) to %s", "已將 %d 個帳號寫入 %s", "已将 %d 个账号写入 %s"},
	"exportKeep":             {"Keep the passphrase safe: it cannot be recovered, and anyone with both the file and the passphrase can sign in to these accounts.", "請妥善保管密碼：密碼無法找回，而且同時拿到檔案和密碼的人就能登入這些帳號。", "请妥善保管密码：密码无法找回，而且同时拿到文件和密码的人就能登录这些账号。"},
	"exportRotation":         {"Note: Codex and Claude Code renew their logins on their own (Claude about every 8 hours, Codex about every 10 days), and each renewal signs out the same login on any other computer. Use this file to move accounts to another computer; to keep using an account on both, sign in on each computer instead (`cxswap login`, `ccswap login`).", "提醒：Codex 與 Claude Code 會自動更新登入（Claude 約每 8 小時、Codex 約每 10 天），每次更新都會讓其他電腦上的同一份登入失效。這個檔案適合把帳號搬到另一台電腦；兩台都要用的話，請在每台各自登入（`cxswap login`、`ccswap login`）。", "提醒：Codex 与 Claude Code 会自动更新登录（Claude 约每 8 小时、Codex 约每 10 天），每次更新都会让其他电脑上的同一份登录失效。这个文件适合把账号搬到另一台电脑；两台都要用的话，请在每台各自登录（`cxswap login`、`ccswap login`）。"},
	"plainWarning":           {"WARNING: --plain writes the tokens without encryption. Anyone who gets this file can sign in to these accounts; keep it out of synced folders, chats and email, and delete it after use.\nWrite the accounts unencrypted? [y/N] ", "警告：--plain 會以明文寫出 token，任何拿到這個檔案的人都能登入這些帳號；請不要放進雲端同步資料夾、聊天軟體或 email，用完請刪除。\n確定要以明文匯出嗎？[y/N] ", "警告：--plain 会以明文写出 token，任何拿到这个文件的人都能登录这些账号；请不要放进云同步文件夹、聊天软件或邮件，用完请删除。\n确定要以明文导出吗？[y/N] "},
	"plainType":              {"Type plaintext to confirm: ", "請輸入 plaintext 確認：", "请输入 plaintext 确认："},
	"plainNeedsTerminal":     {"--plain must be confirmed in an interactive terminal", "--plain 需要在互動式終端機中確認", "--plain 需要在交互式终端中确认"},
	"plainWritten":           {"This file is NOT encrypted; delete it as soon as it has been imported.", "這個檔案沒有加密，匯入後請立即刪除。", "这个文件没有加密，导入后请立即删除。"},
	"passphraseTerminal":     {"the passphrase must be typed in an interactive terminal", "需要在互動式終端機中輸入密碼", "需要在交互式终端中输入密码"},
	"passphraseNew":          {"Passphrase (at least %d characters): ", "設定密碼（至少 %d 個字元）：", "设置密码（至少 %d 个字符）："},
	"passphraseRepeat":       {"Repeat the passphrase: ", "再輸入一次密碼：", "再输入一次密码："},
	"passphraseShort":        {"the passphrase must be at least %d characters", "密碼至少要 %d 個字元", "密码至少需要 %d 个字符"},
	"passphraseMismatch":     {"the passphrases do not match", "兩次輸入的密碼不一致", "两次输入的密码不一致"},
	"passphraseAsk":          {"Passphrase: ", "密碼：", "密码："},
	"passphraseWrong":        {"wrong passphrase, or the file is damaged", "密碼錯誤，或檔案已損毀", "密码错误，或文件已损坏"},
	"importNotExport":        {"not an agentswap export file", "不是 agentswap 的匯出檔", "不是 agentswap 的导出文件"},
	"importNewer":            {"this file was exported by a newer agentswap; run `agentswap update` first", "這個檔案是由較新版本的 agentswap 匯出的，請先執行 `agentswap update`", "这个文件是由较新版本的 agentswap 导出的，请先运行 `agentswap update`"},
	"importUnknownAgent":     {"Not imported: %d account(s) of unknown agent %q", "未匯入：不認識的 agent %[2]q 的 %[1]d 個帳號", "未导入：未知 agent %[2]q 的 %[1]d 个账号"},
	"importNone":             {"No accounts to import in this file.", "這個檔案裡沒有可匯入的帳號。", "这个文件里没有可导入的账号。"},
	"importDelete":           {"Delete %s once you no longer need it.", "不再需要時，請刪除 %s。", "不再需要时，请删除 %s。"},
	"importPlainDelete":      {"%s is not encrypted; delete it now.", "%s 沒有加密，請立即刪除。", "%s 没有加密，请立即删除。"},
	"importFileIncomplete":   {"%d account(s) were not imported; see the messages above", "有 %d 個帳號沒有匯入，請見上方訊息", "有 %d 个账号没有导入，请见上方信息"},
	"keyring":                {"Codex stores credentials in the OS keyring (cli_auth_credentials_store); only \"file\" is supported", "Codex 設定為把憑證存在系統鑰匙圈（cli_auth_credentials_store），目前只支援 \"file\" 模式", "Codex 设置为把凭证存放在系统钥匙串（cli_auth_credentials_store），目前只支持 \"file\" 模式"},
	"usageAgentswap":         {"Usage: agentswap [command]\n\n  agentswap status                 show usage of every saved account of every agent\n  agentswap usage                  same as `status`\n  agentswap login [agent]          sign in and save an account (optional alias after agent)\n  agentswap codex <command>        same as `cxswap <command>`\n  agentswap claude <command>       same as `ccswap <command>`\n  agentswap antigravity <command>  same as `agswap <command>`\n  agentswap export <file>          save the accounts of every agent to a passphrase-protected file (--plain: unencrypted)\n  agentswap import <file>          import accounts from an export file\n  agentswap lang [language]        list the languages, or set one by number or code\n  agentswap link                   create cxswap, codexswap, ccswap, claudeswap, agswap and agyswap next to agentswap\n  agentswap unlink                 remove those commands\n  agentswap update                 update agentswap to the latest release\n  agentswap version                show the version\n\nRun `cxswap help`, `ccswap help` or `agswap help` for the commands of each agent.\n", "用法：agentswap [指令]\n\n  agentswap status                 顯示所有 agent 已存帳號的用量\n  agentswap usage                  等同 `status`\n  agentswap login [工具]           登入並儲存帳號，可在工具名稱後加上別名\n  agentswap codex <指令>           等同 `cxswap <指令>`\n  agentswap claude <指令>          等同 `ccswap <指令>`\n  agentswap antigravity <指令>     等同 `agswap <指令>`\n  agentswap export <檔案>          把所有 agent 的帳號匯出成以密碼加密的檔案（--plain：不加密）\n  agentswap import <檔案>          從匯出檔匯入帳號\n  agentswap lang [語言]            列出可用語言，或以編號、代碼設定\n  agentswap link                   在 agentswap 旁建立 cxswap、codexswap、ccswap、claudeswap、agswap、agyswap\n  agentswap unlink                 移除上述指令\n  agentswap update                 更新到最新版本\n  agentswap version                顯示版本\n\n各 agent 的指令請執行 `cxswap help`、`ccswap help` 或 `agswap help`。\n", "用法：agentswap [命令]\n\n  agentswap status                 显示所有 agent 已保存账号的用量\n  agentswap usage                  等同 `status`\n  agentswap login [工具]           登录并保存账号，可在工具名称后加上别名\n  agentswap codex <命令>           等同 `cxswap <命令>`\n  agentswap claude <命令>          等同 `ccswap <命令>`\n  agentswap antigravity <命令>     等同 `agswap <命令>`\n  agentswap export <文件>          把所有 agent 的账号导出为用密码加密的文件（--plain：不加密）\n  agentswap import <文件>          从导出文件导入账号\n  agentswap lang [语言]            列出可用语言，或以编号、代码设置\n  agentswap link                   在 agentswap 旁创建 cxswap、codexswap、ccswap、claudeswap、agswap、agyswap\n  agentswap unlink                 移除上述命令\n  agentswap update                 更新到最新版本\n  agentswap version                显示版本\n\n各 agent 的命令请运行 `cxswap help`、`ccswap help` 或 `agswap help`。\n"},
	"usage":                  {"Usage: %[1]s [command]\n\n  %[1]s status [account]        show usage of every saved account; give an account to show only that one\n  %[1]s usage [account]         same as `status`\n  %[1]s list                    show account numbers, aliases and switch commands\n  %[1]s <account>               switch to an account\n  %[1]s <account> --yes         switch, closing running sessions without asking\n  %[1]s switch <account>        same as above, spelled out\n  %[1]s -                       switch back to the previous account\n  %[1]s add [alias]             save the account that is signed in now\n  %[1]s login [alias]           sign in to another account and save it; the current one stays signed in\n  %[1]s alias <account> [name]  set an alias; leave out the name to clear it\n  %[1]s rm <account>            forget a saved account (it stays signed in)\n  %[1]s export <file>           save the accounts to a passphrase-protected file (--plain: unencrypted)\n  %[1]s import <file>           import accounts from an export file\n  %[1]s version                 show the version\n\n<account> is the number shown by `%[1]s list`, an alias or an email; a unique part of an alias or email also works.\nAfter switching, restart open Codex CLI sessions, the IDE extension and the desktop app; the app-server daemon is restarted for you.\n\nOther commands: agentswap status (all agents), agentswap <codex|claude|antigravity> ..., cxswap/codexswap, ccswap/claudeswap, agswap/agyswap\nSetup: `agentswap link` creates those commands next to agentswap; `agentswap unlink` removes them\nLanguage: `agentswap lang` lists the languages and sets one\n", "用法：%[1]s [指令]\n\n  %[1]s status [帳號]           顯示所有已存帳號的用量；指定帳號時只顯示該帳號\n  %[1]s usage [帳號]            等同 `status`\n  %[1]s list                    列出帳號編號、別名與切換指令\n  %[1]s <帳號>                  切換到指定帳號\n  %[1]s <帳號> --yes            切換，並直接結束執行中的程式（不詢問）\n  %[1]s switch <帳號>           同上，完整寫法\n  %[1]s -                       切回上一個帳號\n  %[1]s add [別名]              儲存目前登入的帳號\n  %[1]s login [別名]            登入其他帳號並儲存，目前的帳號維持登入\n  %[1]s alias <帳號> [別名]     設定別名；省略別名則清除\n  %[1]s rm <帳號>               移除已存帳號（不會登出該帳號）\n  %[1]s export <檔案>           把帳號匯出成以密碼加密的檔案（--plain：不加密）\n  %[1]s import <檔案>           從匯出檔匯入帳號\n  %[1]s version                 顯示版本\n\n<帳號> 可以是 `%[1]s list` 顯示的編號、別名或 email；別名或 email 只要能唯一辨識，打一部分也可以。\n切換後請重新啟動已開啟的 Codex CLI、IDE 擴充功能與桌面版；app-server daemon 會自動重新啟動。\n\n其他指令：agentswap status（所有 agent）、agentswap <codex|claude|antigravity> ...、cxswap/codexswap、ccswap/claudeswap、agswap/agyswap\n設定：`agentswap link` 會在 agentswap 旁建立上述指令，`agentswap unlink` 則移除\n語言：`agentswap lang` 列出可用語言並設定\n", "用法：%[1]s [命令]\n\n  %[1]s status [账号]           显示所有已保存账号的用量；指定账号时只显示该账号\n  %[1]s usage [账号]            等同 `status`\n  %[1]s list                    列出账号编号、别名和切换命令\n  %[1]s <账号>                  切换到指定账号\n  %[1]s <账号> --yes            切换，并直接结束运行中的程序（不询问）\n  %[1]s switch <账号>           同上，完整写法\n  %[1]s -                       切回上一个账号\n  %[1]s add [别名]              保存当前登录的账号\n  %[1]s login [别名]            登录其他账号并保存，当前账号保持登录\n  %[1]s alias <账号> [别名]     设置别名；省略别名则清除\n  %[1]s rm <账号>               移除已保存的账号（不会退出该账号的登录）\n  %[1]s export <文件>           把账号导出为用密码加密的文件（--plain：不加密）\n  %[1]s import <文件>           从导出文件导入账号\n  %[1]s version                 显示版本\n\n<账号> 可以是 `%[1]s list` 显示的编号、别名或 email；别名或 email 只要能唯一识别，输入一部分也可以。\n切换后请重启已打开的 Codex CLI、IDE 扩展和桌面版；app-server daemon 会自动重启。\n\n其他命令：agentswap status（所有 agent）、agentswap <codex|claude|antigravity> ...、cxswap/codexswap、ccswap/claudeswap、agswap/agyswap\n设置：`agentswap link` 会在 agentswap 旁创建上述命令，`agentswap unlink` 则移除\n语言：`agentswap lang` 列出可用语言并设置\n"},
	"usageClaude":            {"Usage: %[1]s [command]\n\n  %[1]s status [account]        show usage of every saved account; give an account to show only that one\n  %[1]s usage [account]         same as `status`\n  %[1]s list                    show account numbers, aliases and switch commands\n  %[1]s <account>               switch to an account\n  %[1]s <account> --yes         switch, closing running sessions without asking\n  %[1]s switch <account>        same as above, spelled out\n  %[1]s -                       switch back to the previous account\n  %[1]s add [alias]             save the account that is signed in now\n  %[1]s login [alias]           sign in to another account and save it; the current one stays signed in\n  %[1]s alias <account> [name]  set an alias; leave out the name to clear it\n  %[1]s rm <account>            forget a saved account (it stays signed in)\n  %[1]s export <file>           save the accounts to a passphrase-protected file (--plain: unencrypted)\n  %[1]s import [file]           import accounts from an export file; without a file, from another tool\n  %[1]s version                 show the version\n\n<account> is the number shown by `%[1]s list`, an alias or an email; a unique part of an alias or email also works.\nRunning Claude Code sessions follow a switch on their next request.\n\nOther commands: agentswap status (all agents), agentswap <codex|claude|antigravity> ..., cxswap/codexswap, ccswap/claudeswap, agswap/agyswap\nSetup: `agentswap link` creates those commands next to agentswap; `agentswap unlink` removes them\nLanguage: `agentswap lang` lists the languages and sets one\n", "用法：%[1]s [指令]\n\n  %[1]s status [帳號]           顯示所有已存帳號的用量；指定帳號時只顯示該帳號\n  %[1]s usage [帳號]            等同 `status`\n  %[1]s list                    列出帳號編號、別名與切換指令\n  %[1]s <帳號>                  切換到指定帳號\n  %[1]s <帳號> --yes            切換，並直接結束執行中的程式（不詢問）\n  %[1]s switch <帳號>           同上，完整寫法\n  %[1]s -                       切回上一個帳號\n  %[1]s add [別名]              儲存目前登入的帳號\n  %[1]s login [別名]            登入其他帳號並儲存，目前的帳號維持登入\n  %[1]s alias <帳號> [別名]     設定別名；省略別名則清除\n  %[1]s rm <帳號>               移除已存帳號（不會登出該帳號）\n  %[1]s export <檔案>           把帳號匯出成以密碼加密的檔案（--plain：不加密）\n  %[1]s import [檔案]           從匯出檔匯入帳號；不指定檔案時從其他工具匯入\n  %[1]s version                 顯示版本\n\n<帳號> 可以是 `%[1]s list` 顯示的編號、別名或 email；別名或 email 只要能唯一辨識，打一部分也可以。\n切換後，執行中的 Claude Code 會在下一次請求時改用新帳號。\n\n其他指令：agentswap status（所有 agent）、agentswap <codex|claude|antigravity> ...、cxswap/codexswap、ccswap/claudeswap、agswap/agyswap\n設定：`agentswap link` 會在 agentswap 旁建立上述指令，`agentswap unlink` 則移除\n語言：`agentswap lang` 列出可用語言並設定\n", "用法：%[1]s [命令]\n\n  %[1]s status [账号]           显示所有已保存账号的用量；指定账号时只显示该账号\n  %[1]s usage [账号]            等同 `status`\n  %[1]s list                    列出账号编号、别名和切换命令\n  %[1]s <账号>                  切换到指定账号\n  %[1]s <账号> --yes            切换，并直接结束运行中的程序（不询问）\n  %[1]s switch <账号>           同上，完整写法\n  %[1]s -                       切回上一个账号\n  %[1]s add [别名]              保存当前登录的账号\n  %[1]s login [别名]            登录其他账号并保存，当前账号保持登录\n  %[1]s alias <账号> [别名]     设置别名；省略别名则清除\n  %[1]s rm <账号>               移除已保存的账号（不会退出该账号的登录）\n  %[1]s export <文件>           把账号导出为用密码加密的文件（--plain：不加密）\n  %[1]s import [文件]           从导出文件导入账号；不指定文件时从其他工具导入\n  %[1]s version                 显示版本\n\n<账号> 可以是 `%[1]s list` 显示的编号、别名或 email；别名或 email 只要能唯一识别，输入一部分也可以。\n切换后，运行中的 Claude Code 会在下一次请求时改用新账号。\n\n其他命令：agentswap status（所有 agent）、agentswap <codex|claude|antigravity> ...、cxswap/codexswap、ccswap/claudeswap、agswap/agyswap\n设置：`agentswap link` 会在 agentswap 旁创建上述命令，`agentswap unlink` 则移除\n语言：`agentswap lang` 列出可用语言并设置\n"},
	"usageAntigravity":       {"Usage: %[1]s [command]\n\n  %[1]s status [account]        show usage of every saved account; give an account to show only that one\n  %[1]s usage [account]         same as `status`\n  %[1]s list                    show account numbers, aliases and switch commands\n  %[1]s <account>               switch to an account\n  %[1]s <account> --yes         switch, closing running sessions without asking\n  %[1]s switch <account>        same as above, spelled out\n  %[1]s -                       switch back to the previous account\n  %[1]s add [alias]             save the account that is signed in now\n  %[1]s login [alias]           open agy to sign in and save the new active account\n  %[1]s alias <account> [name]  set an alias; leave out the name to clear it\n  %[1]s rm <account>            forget a saved account (it stays signed in)\n  %[1]s export <file>           save the accounts to a passphrase-protected file (--plain: unencrypted)\n  %[1]s import <file>           import accounts from an export file\n  %[1]s version                 show the version\n\n<account> is the number shown by `%[1]s list`, an alias or an email; a unique part of an alias or email also works.\nSign in to the new account in agy, then press Ctrl+D to save it and return.\nSwitching offers to close running agy processes (including `agy remote-control`), which would write the old account back; the next agy you start uses the new account.\n\nOther commands: agentswap status (all agents), agentswap <codex|claude|antigravity> ..., cxswap/codexswap, ccswap/claudeswap, agswap/agyswap\nSetup: `agentswap link` creates those commands next to agentswap; `agentswap unlink` removes them\nLanguage: `agentswap lang` lists the languages and sets one\n", "用法：%[1]s [指令]\n\n  %[1]s status [帳號]           顯示所有已存帳號的用量；指定帳號時只顯示該帳號\n  %[1]s usage [帳號]            等同 `status`\n  %[1]s list                    列出帳號編號、別名與切換指令\n  %[1]s <帳號>                  切換到指定帳號\n  %[1]s <帳號> --yes            切換，並直接結束執行中的程式（不詢問）\n  %[1]s switch <帳號>           同上，完整寫法\n  %[1]s -                       切回上一個帳號\n  %[1]s add [別名]              儲存目前登入的帳號\n  %[1]s login [別名]            開啟 agy 登入，並儲存新的使用中帳號\n  %[1]s alias <帳號> [別名]     設定別名；省略別名則清除\n  %[1]s rm <帳號>               移除已存帳號（不會登出該帳號）\n  %[1]s export <檔案>           把帳號匯出成以密碼加密的檔案（--plain：不加密）\n  %[1]s import <檔案>           從匯出檔匯入帳號\n  %[1]s version                 顯示版本\n\n<帳號> 可以是 `%[1]s list` 顯示的編號、別名或 email；別名或 email 只要能唯一辨識，打一部分也可以。\n請在 agy 登入新帳號，完成後按 Ctrl+D 返回並儲存。\n切換時會詢問是否結束執行中的 agy（包含 `agy remote-control`），否則它會把舊帳號寫回去；之後啟動的 agy 就會使用新帳號。\n\n其他指令：agentswap status（所有 agent）、agentswap <codex|claude|antigravity> ...、cxswap/codexswap、ccswap/claudeswap、agswap/agyswap\n設定：`agentswap link` 會在 agentswap 旁建立上述指令，`agentswap unlink` 則移除\n語言：`agentswap lang` 列出可用語言並設定\n", "用法：%[1]s [命令]\n\n  %[1]s status [账号]           显示所有已保存账号的用量；指定账号时只显示该账号\n  %[1]s usage [账号]            等同 `status`\n  %[1]s list                    列出账号编号、别名和切换命令\n  %[1]s <账号>                  切换到指定账号\n  %[1]s <账号> --yes            切换，并直接结束运行中的程序（不询问）\n  %[1]s switch <账号>           同上，完整写法\n  %[1]s -                       切回上一个账号\n  %[1]s add [别名]              保存当前登录的账号\n  %[1]s login [别名]            打开 agy 登录并保存新的使用中账号\n  %[1]s alias <账号> [别名]     设置别名；省略别名则清除\n  %[1]s rm <账号>               移除已保存的账号（不会退出该账号的登录）\n  %[1]s export <文件>           把账号导出为用密码加密的文件（--plain：不加密）\n  %[1]s import <文件>           从导出文件导入账号\n  %[1]s version                 显示版本\n\n<账号> 可以是 `%[1]s list` 显示的编号、别名或 email；别名或 email 只要能唯一识别，输入一部分也可以。\n请在 agy 登录新账号，完成后按 Ctrl+D 返回并保存。\n切换时会询问是否结束运行中的 agy（包括 `agy remote-control`），否则它会把旧账号写回去；之后启动的 agy 就会使用新账号。\n\n其他命令：agentswap status（所有 agent）、agentswap <codex|claude|antigravity> ...、cxswap/codexswap、ccswap/claudeswap、agswap/agyswap\n设置：`agentswap link` 会在 agentswap 旁创建上述命令，`agentswap unlink` 则移除\n语言：`agentswap lang` 列出可用语言并设置\n"},
}

func (l Lang) T(key string, args ...any) string {
	m, ok := messages[key]
	if !ok {
		return key
	}
	s := m[l]
	if s == "" {
		s = m[En]
	}
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

func (l Lang) Ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return l.T("justNow")
	case d < time.Hour:
		return l.T("agoMinutes", int(d.Minutes()))
	case d < 48*time.Hour:
		return l.T("agoHours", int(d.Hours()))
	default:
		return l.T("agoDays", int(d.Hours()/24))
	}
}

func (l Lang) WindowTitle(minutes int, label string) string {
	name := l.WindowName(minutes)
	if label == "" {
		return name
	}
	return l.T("windowModel", name, label)
}

func (l Lang) WindowName(minutes int) string {
	switch {
	case minutes == 7*24*60:
		return l.T("week")
	case minutes > 0 && minutes%(24*60) == 0:
		return l.T("limitDays", minutes/(24*60))
	case minutes > 0 && minutes%60 == 0:
		return l.T("limitHours", minutes/60)
	default:
		return l.T("limitMinutes", minutes)
	}
}
