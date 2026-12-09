package site

import "time"

// DefaultHomeContent is the canonical home page copy. It mirrors the copy that
// was previously hard-coded in HomeView.vue and is what a brand new deployment
// serves until an administrator edits the page.
func DefaultHomeContent() HomeContent {
	return HomeContent{
		Eyebrow:        "KAPOJ // ONLINE JUDGE",
		Title:          "欢迎来到",
		TitleHighlight: "kapOJ",
		Tagline:        "每一次提交，都是向更高 Rating 迈进一步。",
		Description:    "从第一道题开始，构建你的竞赛档案。用真实的提交、比赛与成长记录，见证每一次进步。",
		PrimaryCTA: Link{
			Icon:        "pi pi-arrow-right",
			IconPos:     "right",
			Title:       "开始刷题",
			Description: "",
			To:          "/problems",
		},
		SecondaryCTA: Link{
			Icon:        "pi pi-trophy",
			IconPos:     "left",
			Title:       "浏览比赛",
			Description: "",
			To:          "/contests",
		},
		QuickTitle: "快速开始",
		QuickLinks: []Link{
			{
				Icon:        "pi pi-book",
				IconPos:     "left",
				Title:       "题库",
				Description: "按难度与标签筛选，从一道适合你的题开始。",
				To:          "/problems",
			},
			{
				Icon:        "pi pi-trophy",
				IconPos:     "left",
				Title:       "比赛",
				Description: "参加 ICPC / IOI / OI 赛制，在实时榜单中验证实力。",
				To:          "/contests",
			},
			{
				Icon:        "pi pi-chart-line",
				IconPos:     "left",
				Title:       "排行榜",
				Description: "查看 Rating、活跃度与贡献榜，找到下一个目标。",
				To:          "/leaderboard",
			},
			{
				Icon:        "pi pi-list-check",
				IconPos:     "left",
				Title:       "测评记录",
				Description: "追踪每次提交的状态、耗时与内存表现。",
				To:          "/submissions",
			},
		},
		GrowthTitle: "成长中心",
		GrowthLinks: []Link{
			{
				Icon:        "pi pi-star",
				IconPos:     "left",
				Title:       "成就墙",
				Description: "解锁荣誉节点，收藏属于你的高光时刻。",
				To:          "/achievements",
			},
			{
				Icon:        "pi pi-check-square",
				IconPos:     "left",
				Title:       "任务大厅",
				Description: "领取限时任务，完成挑战赢取金币奖励。",
				To:          "/tasks",
			},
			{
				Icon:        "pi pi-shop",
				IconPos:     "left",
				Title:       "徽章商城",
				Description: "用金币收藏徽章，组合你的专属展示。",
				To:          "/shop/badges",
			},
			{
				Icon:        "pi pi-crown",
				IconPos:     "left",
				Title:       "称号商店",
				Description: "解锁称号，展示你的竞赛身份与风格。",
				To:          "/shop/titles",
			},
		},
		GuestTitle:       "登录后记录你的成长",
		GuestDescription: "保存每一次提交，积累 Rating，领取任务奖励，并用金币装扮你的徽章与称号。",
	}
}

// DefaultSiteVersion is the canonical version shown in the footer and shell
// until an administrator changes it.
const DefaultSiteVersion = "V1.0"

// DefaultThanksContent is the canonical thanks page copy. The donor list starts
// empty.
func DefaultThanksContent() ThanksContent {
	return ThanksContent{
		Message: "感谢每一位愿意支持 kapOJ 的人。你们的帮助，让这个平台可以继续运转、继续变好。",
		Donors:  []string{},
	}
}

// DefaultAboutContent is the original starter copy for the about page. It is
// deliberately generic and not copied verbatim from another platform.
func DefaultAboutContent() AboutContent {
	return AboutContent{
		About: `## 关于 kapOJ

kapOJ 是一个面向算法学习与竞赛训练的在线评测平台。我们提供题库、比赛、排行榜、学习路线与成长记录，帮助你把每一次练习变成可见的进步。

平台仍在持续建设，欢迎通过页脚的联系方式提出建议。`,
		Contact: `## 联系我们

如果你在使用过程中遇到问题，或有功能建议、合作意向，欢迎通过页脚公布的联系方式与我们联系。

提交问题时，请尽量附上账号、页面地址、操作步骤和错误截图，方便我们定位。`,
		Privacy: `## 隐私政策

我们只收集运行服务所必需的信息，包括账号信息、登录状态、提交记录与必要的访问日志。

这些信息用于提供评测、比赛、排行榜与账号安全服务，不会用于与平台服务无关的用途。密码等敏感信息会以不可逆方式存储。`,
		Terms: `## 服务条款

使用 kapOJ 即表示你同意遵守本条款及平台公布的各项规则。

请合理使用平台资源，不要进行干扰服务、批量爬取、账号共享、发布违法或侵权内容等滥用行为。对于违规行为，平台有权限制或终止相关账号的使用。`,
		Help: `## 帮助文档

### 评测状态

- Accepted：程序输出与标准答案一致。
- Wrong Answer：输出与标准答案不一致。
- Time Limit Exceeded：运行时间超过限制。
- Memory Limit Exceeded：运行内存超过限制。
- Runtime Error：运行时错误。
- Compile Error：编译失败。

### 比赛与提交

不同比赛可能采用 ICPC、IOI 或 OI 赛制，具体提交与排名规则以比赛页面说明为准。`,
	}
}

// DefaultFooterInput is the initial footer configuration used when the
// singleton row is first created.
func DefaultFooterInput() FooterInput {
	return FooterInput{
		StartedAt:  time.Now().UTC(),
		Copyright:  "© kapOJ",
		ShowVisits: true,
	}
}

// DefaultCompanionSettings is the site-wide companion configuration served
// until an administrator overrides it.
func DefaultCompanionSettings() CompanionSettings {
	return CompanionSettings{
		Enabled:              true,
		Name:                 "Koj",
		DefaultActivityLevel: "normal",
		ContestMute:          true,
		AllowUserDisable:     true,
	}
}
