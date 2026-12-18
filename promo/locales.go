package main

// Messages holds every on-screen string of the film in one language.
type Messages struct {
	// Cover.
	CoverEyebrow, CoverHeadline1, CoverHeadline2, CoverSubline string
	CoverChip1, CoverChip2, CoverChip3                         string
	CoverPeek                                                  string

	// Session scene.
	SessionEyebrow, SessionTitle1, SessionTitle2, SessionCaption string
	SessionPill1, SessionPill2, SessionPill3                     string

	// Survive scene.
	SurviveEyebrow, SurviveTitle1, SurviveTitle2, SurviveCaption string

	// Trust scene.
	TrustEyebrow, TrustTitle1, TrustTitle2                     string
	TrustHostLabel, TrustHostSub, TrustPeerLabel, TrustPeerSub string
	TrustTile1Title, TrustTile1Body                            string
	TrustTile2Title, TrustTile2Body                            string
	TrustTile3Title, TrustTile3Body                            string
	TrustTile4Title, TrustTile4Body                            string
	TrustPill1, TrustPill2, TrustPill3                         string

	// Ending scene.
	EndingEyebrow, EndingTitle                           string
	EndingMeta1, EndingMeta2, EndingMeta3, EndingTagline string

	// Shared labels.
	ProcessLabel string
}

// languages lists the rendered languages in output order.
var languages = []string{"en", "zh-Hans"}

var catalogs = map[string]Messages{
	"en": {
		CoverEyebrow:   "fdaio / tyd · Apache-2.0 · Go · single binary",
		CoverHeadline1: "Persistent, remotely",
		CoverHeadline2: "attachable terminal sessions.",
		CoverSubline:   "Sessions outlive the client and the daemon.",
		CoverChip1:     "one binary",
		CoverChip2:     "Ed25519 pairing",
		CoverChip3:     "QUIC + relay",
		CoverPeek:      "tyd session create --detach",

		SessionEyebrow: "01 · SESSIONS",
		SessionTitle1:  "One binary.",
		SessionTitle2:  "Daemon + client.",
		SessionCaption: "Each session runs in its own process under ~/.tyd/live/.",
		SessionPill1:   "detached",
		SessionPill2:   "reattach",
		SessionPill3:   "aliases",

		SurviveEyebrow: "02 · SURVIVE",
		SurviveTitle1:  "Outlives the client —",
		SurviveTitle2:  "and the daemon.",
		SurviveCaption: "Same session, same id — it survived the restart.",

		TrustEyebrow:    "03 · PAIRING & TRUST",
		TrustTitle1:     "Pairs by token,",
		TrustTitle2:     "not by account.",
		TrustHostLabel:  "HOST",
		TrustHostSub:    "single-use · expires in 10 min",
		TrustPeerLabel:  "PEER",
		TrustPeerSub:    "Ed25519 key challenge-response",
		TrustTile1Title: "Approval gate",
		TrustTile1Body:  "full · pre · post",
		TrustTile2Title: "Watch read-only",
		TrustTile2Body:  "follow without typing",
		TrustTile3Title: "Direct, then relay",
		TrustTile3Body:  "QUIC first · relay on dual NAT",
		TrustTile4Title: "Audit log",
		TrustTile4Body:  "hash-chained control events",
		TrustPill1:      "no account",
		TrustPill2:      "no sudo",
		TrustPill3:      "self-hostable relay",

		EndingEyebrow: "04 · INSTALL",
		EndingTitle:   "Start in one line.",
		EndingMeta1:   "per-user · no sudo",
		EndingMeta2:   "Linux · macOS · FreeBSD",
		EndingMeta3:   "Apache-2.0",
		EndingTagline: "Sessions outlive the client — and the daemon.",

		ProcessLabel: "PROCESS MODEL",
	},
	"zh-Hans": {
		CoverEyebrow:   "fdaio / tyd · Apache-2.0 · Go · 单一二进制",
		CoverHeadline1: "持久、可远程接入的",
		CoverHeadline2: "终端会话",
		CoverSubline:   "会话在客户端与守护进程退出后继续运行",
		CoverChip1:     "单一二进制",
		CoverChip2:     "Ed25519 配对",
		CoverChip3:     "QUIC + 中继",
		CoverPeek:      "tyd session create --detach",

		SessionEyebrow: "01 · 会话",
		SessionTitle1:  "一个二进制。",
		SessionTitle2:  "守护进程 + 客户端。",
		SessionCaption: "每个会话运行在 ~/.tyd/live/ 下的独立进程中。",
		SessionPill1:   "分离运行",
		SessionPill2:   "重新接入",
		SessionPill3:   "会话别名",

		SurviveEyebrow: "02 · 存活",
		SurviveTitle1:  "比客户端更持久——",
		SurviveTitle2:  "也比守护进程更持久。",
		SurviveCaption: "同一会话，同一 id——它挺过了重启。",

		TrustEyebrow:    "03 · 配对与信任",
		TrustTitle1:     "凭令牌配对，",
		TrustTitle2:     "无需账号。",
		TrustHostLabel:  "主机",
		TrustHostSub:    "一次性 · 10 分钟后过期",
		TrustPeerLabel:  "对端",
		TrustPeerSub:    "Ed25519 密钥质询-响应",
		TrustTile1Title: "审批门",
		TrustTile1Body:  "full · pre · post 三档",
		TrustTile2Title: "只读跟随",
		TrustTile2Body:  "跟随输出，不动键盘",
		TrustTile3Title: "先直连，再中继",
		TrustTile3Body:  "优先 QUIC · 双 NAT 时回退中继",
		TrustTile4Title: "审计日志",
		TrustTile4Body:  "哈希链记录控制事件",
		TrustPill1:      "无需账号",
		TrustPill2:      "无需 sudo",
		TrustPill3:      "中继可自托管",

		EndingEyebrow: "04 · 安装",
		EndingTitle:   "一行命令开始。",
		EndingMeta1:   "按用户安装 · 无需 sudo",
		EndingMeta2:   "Linux · macOS · FreeBSD",
		EndingMeta3:   "Apache-2.0",
		EndingTagline: "会话比客户端更持久——也比守护进程更持久。",

		ProcessLabel: "进程模型",
	},
}

// in returns the messages for lang, falling back to the source language.
func in(lang string) Messages {
	if m, ok := catalogs[lang]; ok {
		return m
	}
	return catalogs[languages[0]]
}
