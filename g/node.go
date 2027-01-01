package g

import (
	"strings"

	"github.com/samber/lo"
)

const (
	NodesMy      = "my_nodes"
	LatestNode   = "latest"
	HotNode      = "hot"
	myNodesTitle = "分享发现 · 分享创造 · 问与答 · 酷工作 · 程序员 · 职场话题 · Solana · 投资 · 奇思妙想 · 硬件 · 游戏开发"
)

var (
	MyNodeKeys = []string{
		"share",
		"create",
		"qna",
		"jobs",
		"programmer",
		"career",
		"solana",
		"invest",
		"ideas",
		"hardware",
		"gamedev",
	}
	OfficialNodes = []GroupNode{
		{
			Key:  "tech",
			Name: "技术",
			Nodes: []string{
				"programmer",
				"python",
				"idev",
				"android",
				"linux",
				"nodejs",
				"cloud",
				"bb",
			},
			NodesTitle: "程序员 · Python · iDev · Android · Linux · Node.js · 云计算 · 宽带症候群",
		},
		{
			Key:  "creative",
			Name: "创意",
			Nodes: []string{
				"create",
				"design",
				"ideas",
			},
			NodesTitle: "分享创造 · 设计 · 奇思妙想",
		},
		{
			Key:  "play",
			Name: "好玩",
			Nodes: []string{
				"share",
				"crypto",
				"games",
				"movie",
				"tv",
				"music",
				"travel",
				"android",
				"afterdark",
			},
			NodesTitle: "分享发现 · 加密货币 · 游戏 · 电影 · 剧集 · 音乐 · 旅行 · Android · 天黑以后",
		},
		{
			Key:  "apple",
			Name: "Apple",
			Nodes: []string{
				"macos",
				"iphone",
				"ipad",
				"macmini",
				"mbp",
				"imac",
				"watch",
				"apple",
			},
			NodesTitle: "macOS · iPhone · iPad · Mac mini · MacBook Pro · iMac ·  WATCH · Apple",
		},
		{
			Key:  "jobs",
			Name: "酷工作",
			Nodes: []string{
				"jobs",
				"cv",
				"career",
				"meet",
				"outsourcing",
			},
			NodesTitle: "酷工作 · 求职 · 职场话题 · 创业组队 · 外包",
		},
		{
			Key:  "deals",
			Name: "交易",
			Nodes: []string{
				"all4all",
				"exchange",
				"free",
				"dn",
				"tuan",
			},
			NodesTitle: "二手交易 · 物物交换 · 免费赠送 · 域名 · 团购",
		},
		{
			Key:  "city",
			Name: "城市",
			Nodes: []string{
				"beijing",
				"shanghai",
				"shenzhen",
				"guangzhou",
				"hangzhou",
				"chengdu",
				"singapore",
				"nyc",
				"la",
			},
			NodesTitle: "北京 · 上海 · 深圳 · 广州 · 杭州 · 成都 · Singapore · New York · Los Angeles",
		},
		{
			Key:  "qna",
			Name: "问与答",
			Nodes: []string{
				"qna",
			},
			NodesTitle: "问与答",
		},
		{
			Key:  HotNode,
			Name: "最热",
			Nodes: []string{
				HotNode,
			},
			NodesTitle: "hot",
		},
		{
			Key:  LatestNode,
			Name: "最新",
			Nodes: []string{
				LatestNode,
			},
			NodesTitle: "latest",
		},
		{
			Key:   NodesMy,
			Name:  "*我的*",
			Nodes: MyNodeKeys,
		},
		{
			Key:  "r2",
			Name: "R2",
			Nodes: []string{
				"share",
				"create",
				"qna",
				"jobs",
				"programmer",
				"career",
				"invest",
				"ideas",
				"hardware",
			},
			NodesTitle: "分享发现 · 分享创造 · 问与答 · 酷工作 · 程序员 · 职场话题 · 投资 · 奇思妙想 · 硬件",
		},
		{
			Key:  "vxna",
			Name: "VXNA",
			Nodes: []string{
				"vxna",
				"rss",
				"planet",
				"blogger",
				"webmaster",
			},
			NodesTitle: "VXNA · RSS · Planet · Blogger · 站长",
		},
	}
)

type GroupNode struct {
	Key        string
	Name       string
	Nodes      []string
	NodesTitle string
}

// PresetNodeOption represents a curated V2EX node selectable in the Settings Center.
type PresetNodeOption struct {
	Key   string
	Title string
}

var PresetNodes = []PresetNodeOption{
	{Key: "programmer", Title: "程序员"},
	{Key: "qna", Title: "问与答"},
	{Key: "create", Title: "分享创造"},
	{Key: "share", Title: "分享发现"},
	{Key: "jobs", Title: "酷工作"},
	{Key: "career", Title: "职场话题"},
	{Key: "go", Title: "Go 编程语言"},
	{Key: "ai", Title: "人工智能"},
	{Key: "openai", Title: "OpenAI"},
	{Key: "python", Title: "Python"},
	{Key: "linux", Title: "Linux"},
	{Key: "cloud", Title: "云计算"},
	{Key: "macos", Title: "macOS"},
	{Key: "apple", Title: "Apple"},
	{Key: "iphone", Title: "iPhone"},
	{Key: "ideas", Title: "奇思妙想"},
	{Key: "invest", Title: "投资"},
	{Key: "crypto", Title: "加密货币"},
	{Key: "solana", Title: "Solana"},
	{Key: "hardware", Title: "硬件"},
	{Key: "gamedev", Title: "游戏开发"},
	{Key: "nodejs", Title: "Node.js"},
	{Key: "rust", Title: "Rust"},
	{Key: "bb", Title: "宽带症候群"},
}

var knownNodeTitles = map[string]string{
	"programmer":  "程序员",
	"qna":         "问与答",
	"create":      "分享创造",
	"share":       "分享发现",
	"jobs":        "酷工作",
	"cv":          "求职",
	"career":      "职场话题",
	"meet":        "创业组队",
	"outsourcing": "外包",
	"go":          "Go",
	"golang":      "Go",
	"ai":          "人工智能",
	"openai":      "OpenAI",
	"claude":      "Claude",
	"python":      "Python",
	"idev":        "iDev",
	"android":     "Android",
	"linux":       "Linux",
	"nodejs":      "Node.js",
	"cloud":       "云计算",
	"bb":          "宽带症候群",
	"design":      "设计",
	"ideas":       "奇思妙想",
	"idea":        "奇思妙想",
	"crypto":      "加密货币",
	"solana":      "Solana",
	"games":       "游戏",
	"gamedev":     "游戏开发",
	"movie":       "电影",
	"tv":          "剧集",
	"music":       "音乐",
	"travel":      "旅行",
	"afterdark":   "天黑以后",
	"macos":       "macOS",
	"iphone":      "iPhone",
	"ipad":        "iPad",
	"macmini":     "Mac mini",
	"mbp":         "MacBook Pro",
	"imac":        "iMac",
	"watch":       "WATCH",
	"apple":       "Apple",
	"all4all":     "二手交易",
	"exchange":    "物物交换",
	"free":        "免费赠送",
	"dn":          "域名",
	"tuan":        "团购",
	"beijing":     "北京",
	"shanghai":    "上海",
	"shenzhen":    "深圳",
	"guangzhou":   "广州",
	"hangzhou":    "杭州",
	"chengdu":     "成都",
	"singapore":   "新加坡",
	"nyc":         "纽约",
	"la":          "洛杉矶",
	"invest":      "投资",
	"hardware":    "硬件",
	"rust":        "Rust",
	"vue":         "Vue.js",
	"react":       "React",
	"vxna":        "VXNA",
	"rss":         "RSS",
	"planet":      "Planet",
	"blogger":     "Blogger",
	"webmaster":   "站长",
	"ml":          "机器学习",
	"fit":         "健康",
	"flood":       "水",
	"flamewar":    "水深火热",
	"pointless":   "无要点",
	"feedback":    "反馈",
	"v2ex":        "V2EX",
}

// NodeDisplayName resolves an English slug to a readable Chinese title when known.
func NodeDisplayName(titleOrSlug string) string {
	trimmed := strings.TrimSpace(titleOrSlug)
	if trimmed == "" {
		return "—"
	}
	if title, ok := knownNodeTitles[strings.ToLower(trimmed)]; ok {
		return title
	}
	return trimmed
}

func (g *GroupNode) Title() string {

	if g.Key != NodesMy {
		return g.NodesTitle
	}

	// 是否有过改动
	title := strings.Join(g.Nodes, " · ")
	defaultTitle := strings.Join(MyNodeKeys, " · ")
	if title == defaultTitle {
		return myNodesTitle
	}

	return title
}

func (g GroupNode) CanChooseApiVersion() bool {

	switch g.Key {
	case NodesMy, LatestNode, HotNode:
		return false
	}

	return true
}
func GetGroupNode(index int) GroupNode {

	groupNode := lo.NthOr(OfficialNodes, index, OfficialNodes[0])
	if groupNode.Key == NodesMy && Config.Get().MyNodes != "" {
		groupNode.Nodes = strings.Split(Config.Get().MyNodes, ",")
	}

	return groupNode
}

func TabNodeIndex(index, add int) int {
	index += add
	if index >= len(OfficialNodes) {
		index = 0
	}

	if index < 0 {
		index = len(OfficialNodes) - 1
	}

	return index
}
