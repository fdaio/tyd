package main

// Messages holds every on-screen string of the film in one language.
type Messages struct {
	// Cover.
	CoverEyebrow, CoverHeadline1, CoverHeadline2, CoverSubline string
	CoverChip1, CoverChip2, CoverChip3                         string
	CoverPeek                                                  string

	// Problem scene.
	ProblemEyebrow, ProblemLead1, ProblemLead2, ProblemClaim1, ProblemClaim2 string

	// Session scene.
	SessionEyebrow, SessionTitle1, SessionTitle2, SessionCaption string
	SessionPill1, SessionPill2, SessionPill3                     string

	// Survive scene.
	SurviveEyebrow, SurviveTitle1, SurviveTitle2, SurviveCaption string

	// Pairing scene.
	PairEyebrow, PairTitle1, PairTitle2    string
	HostLabel, HostSub, PeerLabel, PeerSub string
	PairTile1Title, PairTile1Body          string
	PairTile2Title, PairTile2Body          string
	PairTile3Title, PairTile3Body          string
	PairTile4Title, PairTile4Body          string
	PairPill1, PairPill2, PairPill3        string

	// Transport scene.
	TransportEyebrow, TransportTitle1, TransportTitle2 string
	TransportPeerLabel, TransportHostLabel             string
	TransportDirectTitle, TransportDirectBody          string
	TransportRelayTitle, TransportRelayBody            string
	TransportTile1Title, TransportTile1Body            string
	TransportTile2Title, TransportTile2Body            string
	TransportTile3Title, TransportTile3Body            string
	TransportTile4Title, TransportTile4Body            string
	TransportPill1, TransportPill2                     string

	// Resolve scene.
	ResolveEyebrow, ResolveLead1, ResolveLead2, ResolveSub string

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

		ProblemEyebrow: "THE PROBLEM",
		ProblemLead1:   "Most remote shells die with the",
		ProblemLead2:   "connection, the client, or the daemon.",
		ProblemClaim1:  "tyd is built around",
		ProblemClaim2:  "the opposite assumption.",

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

		PairEyebrow:    "03 · PAIRING & TRUST",
		PairTitle1:     "Pairs by token,",
		PairTitle2:     "not by account.",
		HostLabel:      "HOST",
		HostSub:        "single-use · expires in 10 min",
		PeerLabel:      "PEER",
		PeerSub:        "Ed25519 key challenge-response",
		PairTile1Title: "Ed25519 identity",
		PairTile1Body:  "challenge-response pairing",
		PairTile2Title: "Approval gate",
		PairTile2Body:  "full · pre · post",
		PairTile3Title: "Watch read-only",
		PairTile3Body:  "follow without typing",
		PairTile4Title: "Self-hostable",
		PairTile4Body:  "Control Panel and relay",
		PairPill1:      "no account",
		PairPill2:      "no sudo",
		PairPill3:      "single-use invite",

		TransportEyebrow:     "04 · TRANSPORT & ISOLATION",
		TransportTitle1:      "Works over what",
		TransportTitle2:      "you have.",
		TransportPeerLabel:   "PEER · paired by token",
		TransportHostLabel:   "HOST · tyd up",
		TransportDirectTitle: "QUIC direct",
		TransportDirectBody:  "TLS 1.3 · pinned certificate",
		TransportRelayTitle:  "relay fallback",
		TransportRelayBody:   "dual NAT · ciphertext only",
		TransportTile1Title:  "TLS 1.3, pinned",
		TransportTile1Body:   "pinned server fingerprint",
		TransportTile2Title:  "Relay sees ciphertext",
		TransportTile2Body:   "never reads session bytes",
		TransportTile3Title:  "Sandboxed sessions",
		TransportTile3Body:   "docker or podman · workdir only",
		TransportTile4Title:  "Audit log",
		TransportTile4Body:   "hash-chained control events",
		TransportPill1:       "LAN · WireGuard · Tailscale",
		TransportPill2:       "self-hostable relay",

		ResolveEyebrow: "05 · WHY TYD",
		ResolveLead1:   "Sessions outlive the client —",
		ResolveLead2:   "and the daemon.",
		ResolveSub:     "Persistent, remotely attachable terminal sessions.",

		EndingEyebrow: "06 · INSTALL",
		EndingTitle:   "Start in one line.",
		EndingMeta1:   "per-user · no sudo",
		EndingMeta2:   "Linux · macOS · FreeBSD",
		EndingMeta3:   "Apache-2.0",
		EndingTagline: "One line to install. Sessions keep running.",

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

		ProblemEyebrow: "问题",
		ProblemLead1:   "大多数远程 shell 随连接、",
		ProblemLead2:   "客户端或守护进程一起消失。",
		ProblemClaim1:  "tyd 建立在",
		ProblemClaim2:  "相反的假设之上。",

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

		PairEyebrow:    "03 · 配对与信任",
		PairTitle1:     "凭令牌配对，",
		PairTitle2:     "无需账号。",
		HostLabel:      "主机",
		HostSub:        "一次性 · 10 分钟后过期",
		PeerLabel:      "对端",
		PeerSub:        "Ed25519 密钥质询-响应",
		PairTile1Title: "Ed25519 身份",
		PairTile1Body:  "质询-响应配对",
		PairTile2Title: "审批门",
		PairTile2Body:  "full · pre · post 三档",
		PairTile3Title: "只读跟随",
		PairTile3Body:  "跟随输出，不动键盘",
		PairTile4Title: "可自托管",
		PairTile4Body:  "控制面板与中继",
		PairPill1:      "无需账号",
		PairPill2:      "无需 sudo",
		PairPill3:      "一次性邀请",

		TransportEyebrow:     "04 · 传输与隔离",
		TransportTitle1:      "跑在你已有的",
		TransportTitle2:      "网络上。",
		TransportPeerLabel:   "PEER · 凭令牌配对",
		TransportHostLabel:   "HOST · tyd up",
		TransportDirectTitle: "QUIC 直连",
		TransportDirectBody:  "TLS 1.3 · 固定证书指纹",
		TransportRelayTitle:  "中继回退",
		TransportRelayBody:   "双 NAT · 仅转发密文",
		TransportTile1Title:  "TLS 1.3 证书固定",
		TransportTile1Body:   "固定服务器证书指纹",
		TransportTile2Title:  "中继只见密文",
		TransportTile2Body:   "不读取会话字节",
		TransportTile3Title:  "沙箱会话",
		TransportTile3Body:   "docker/podman · 仅见工作目录",
		TransportTile4Title:  "审计日志",
		TransportTile4Body:   "哈希链记录控制事件",
		TransportPill1:       "LAN · WireGuard · Tailscale",
		TransportPill2:       "中继可自托管",

		ResolveEyebrow: "05 · 为什么是 tyd",
		ResolveLead1:   "会话比客户端更持久——",
		ResolveLead2:   "也比守护进程更持久。",
		ResolveSub:     "持久、可远程接入的终端会话。",

		EndingEyebrow: "06 · 安装",
		EndingTitle:   "一行命令开始。",
		EndingMeta1:   "按用户安装 · 无需 sudo",
		EndingMeta2:   "Linux · macOS · FreeBSD",
		EndingMeta3:   "Apache-2.0",
		EndingTagline: "一行命令安装，会话持续运行。",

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
