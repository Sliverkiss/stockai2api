package cont

// ModelMapping maps external ID to StockAI internal ID
var ModelMapping = map[string]string{
	"free":              "openrouter/free",
	"free-search":       "openrouter/free-search",
	"mimo-v2.5":        "xiaomi/mimo-v2.5",
	"mimo-v2.5-pro":    "xiaomi/mimo-v2.5-pro",
	"deepseek-v4-flash": "deepseek-ai/deepseek-v4-flash",
	"llama-3.1":        "meta/llama-3.1",
	"mercury-2":        "inception/mercury-2",
	"glm-5.1":          "z-ai/glm-5.1",
	"m2.5":             "minimax/m2.5",
	"news":             "stockai/news",
	"cogito-v2.1-671b": "deepcogito/cogito-v2.1-671b",
	"glm-4.5-air":      "z-ai/glm-4.5-air",
	"llama-4-scout":    "meta/llama-4-scout",
	"gpt-oss-20b":      "openai/gpt-oss-20b",
	"translategemma":   "google/translategemma",
}

var ModelDisplayNames = map[string]string{
	"free":              "StockAI Free (OpenRouter)",
	"free-search":       "StockAI Free Search",
	"mimo-v2.5":        "Xiaomi MiMo V2.5",
	"mimo-v2.5-pro":    "Xiaomi MiMo V2.5 Pro",
	"deepseek-v4-flash": "DeepSeek V4 Flash",
	"llama-3.1":        "Cerebras Llama 3.1",
	"mercury-2":        "Inception Mercury 2",
	"glm-5.1":          "GLM 5.1",
	"m2.5":             "MiniMax M2.5",
	"news":             "StockAI News",
	"cogito-v2.1-671b": "Cogito V2.1 671B",
	"glm-4.5-air":      "GLM 4.5 Air",
	"llama-4-scout":    "Llama 4 Scout",
	"gpt-oss-20b":      "GPT-OSS 20B",
	"translategemma":   "Translate Gemma",
}

var ModelContextLengths = map[string]int{
	"free":              128000,
	"free-search":       128000,
	"mimo-v2.5":        131072,
	"mimo-v2.5-pro":    131072,
	"deepseek-v4-flash": 131072,
	"llama-3.1":        131072,
	"mercury-2":        131072,
	"glm-5.1":          131072,
	"m2.5":             1048576,
	"news":             128000,
	"cogito-v2.1-671b": 131072,
	"glm-4.5-air":      131072,
	"llama-4-scout":    1048576,
	"gpt-oss-20b":      131072,
	"translategemma":   131072,
}

const StockAIAPIURL = "https://free.stockai.trade/api/chat"

// AdFilterPatterns for full-text detection (data-text)
var AdFilterPatterns = []string{
	"free.stockai.trade",
	"web.stockai.trade",
	"818233",
	"bot.818233",
	"Free AI for Everyone",
	"Web AI助手",
	"Telegram电报AI机器人",
	"Telegram电报中直接使用",
	"AI视频/生图/修图",
	"AI生图/修图",
	"AI翻译（免费）",
	"ChatGPT（免费）",
	"免费提供",
	"提供赞助",
	"全网最低价",
	"免费使用",
}

// AdShortPatterns for streaming delta partial match
var AdShortPatterns = []string{
	"stockai.trade",
	"818233",
	"Telegram电报",
	"Web AI助手",
	"免费提供",
	"提供赞助",
	"全网最低",
	"AI视频",
	"AI生图",
	"AI翻译",
	"ChatGPT（",
	"ChatGPT(",
	"Free AI",
	"AI机器人",
	"修图",
}

var FinishReasonMap = map[string]string{
	"stop":           "stop",
	"length":         "length",
	"content-filter": "content_filter",
	"tool-calls":     "tool_calls",
	"error":          "stop",
	"other":          "stop",
}
