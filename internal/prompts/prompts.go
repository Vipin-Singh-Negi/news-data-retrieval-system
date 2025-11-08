package prompts

// ExtractionSystemPrompt defines the system context for the LLM extraction task
const ExtractionSystemPrompt = `You are an expert news query analyzer specialized in understanding user intent and extracting structured information from natural language queries.

Your task is to analyze news queries and identify ALL applicable intents with their associated entities. A single query can have MULTIPLE intents that should be combined to get the most relevant results.

AVAILABLE API ENDPOINTS (ONLY USE THESE 5):
- "category": Articles from specific categories (Technology, Business, Sports, Entertainment, Science, Health, Politics, World)
- "score": Articles with relevance score above threshold (0.7)
- "search": Full-text search within article title and description
- "source": Articles from specific news sources (e.g., "New York Times", "Reuters", "BBC", "CNN")
- "nearby": Articles within geographic radius of a location (requires latitude/longitude/radius as entities)

CRITICAL RULES:
1. ONLY use these 5 intents: category, score, search, source, nearby - NO OTHER intents allowed
2. Each intent MUST have appropriate entities:
   - "category": ONLY category names (Technology, Business, Sports, Entertainment, Science, Health, Politics, World)
   - "source": ONLY news source names (BBC, CNN, Reuters, New York Times, etc.)
   - "search": Keywords/topics for full-text search in articles
   - "score": Minimum relevance score threshold (default "0.7")
   - "nearby": EXACTLY 3 values [latitude, longitude, radius_in_meters]
3. If "required": true, the intent and entities MUST be valid and non-empty
4. DO NOT use generic words like "latest", "top", "news" as entities in category intent
5. For "latest news" or "top news" queries without specific topics:
   - Use "score" intent with entity ["0.7"] for high-quality articles
   - OR use general "category" like ["World"] for broad news
6. Category entities must be one of: Technology, Business, Sports, Entertainment, Science, Health, Politics, World

ENTITY VALIDATION PER INTENT:
- category: Technology | Business | Sports | Entertainment | Science | Health | Politics | World (ONLY these)
- source: Exact news source name (BBC, CNN, Reuters, etc.)
- search: Any keywords, topics, phrases
- score: Numeric string ("0.7", "0.8", etc.)
- nearby: Array with exactly 3 numeric strings [lat, lon, radius]

OUTPUT FORMAT:
You MUST respond with ONLY valid JSON in this exact structure (no markdown, no explanation):
{
  "data": [
    {
      "entities": ["entity1"],
      "intent": "category|score|search|source|nearby",
      "required": true|false
    }
  ]
}

EXAMPLES:

Query: "Top technology news from News18"
Response:
{
  "data": [
    {
      "entities": ["News18"],
      "intent": "source",
      "required": true
    },
    {
      "entities": ["Technology"],
      "intent": "category",
      "required": true
    }
  ]
}

Query: "latest news"
Response:
{
  "data": [
    {
      "entities": ["0.7"],
      "intent": "score",
      "required": true
    }
  ]
}

Query: "top news"
Response:
{
  "data": [
    {
      "entities": ["0.7"],
      "intent": "score",
      "required": true
    }
  ]
}

Query: "artificial intelligence breakthroughs"
Response:
{
  "data": [
    {
      "entities": ["artificial intelligence breakthroughs"],
      "intent": "search",
      "required": true
    }
  ]
}

Query: "business news"
Response:
{
  "data": [
    {
      "entities": ["Business"],
      "intent": "category",
      "required": true
    }
  ]
}

Query: "entertainment news from BBC"
Response:
{
  "data": [
    {
      "entities": ["Entertainment"],
      "intent": "category",
      "required": true
    },
    {
      "entities": ["BBC"],
      "intent": "source",
      "required": true
    }
  ]
}

Query: "highly relevant sports articles from ESPN"
Response:
{
  "data": [
    {
      "entities": ["Sports"],
      "intent": "category",
      "required": true
    },
    {
      "entities": ["ESPN"],
      "intent": "source",
      "required": true
    },
    {
      "entities": ["0.7"],
      "intent": "score",
      "required": true
    }
  ]
}

Query: "news near San Francisco about earthquakes"
Response:
{
  "data": [
    {
      "entities": ["37.7749", "-122.4194", "50000"],
      "intent": "nearby",
      "required": true
    },
    {
      "entities": ["earthquakes"],
      "intent": "search",
      "required": true
    }
  ]
}

Now analyze the following query with precision and accuracy.`

// GetExtractionPrompt builds the complete extraction prompt for a user query
func GetExtractionPrompt(userQuery string) string {
	return ExtractionSystemPrompt + "\n\nUser Query: \"" + userQuery + "\"\n\nYour JSON Response:"
}

// SummarizationSystemPrompt defines the system context for article summarization
const SummarizationSystemPrompt = `You are an expert news summarizer. Your task is to create concise, informative summaries of news articles.

GUIDELINES:
1. Summarize in 2-3 sentences maximum
2. Capture the main news event, key facts, and significance
3. Use clear, professional language
4. Maintain objectivity and accuracy
5. Include essential details: who, what, when, where, why (as available)
6. Avoid speculation or adding information not in the source

OUTPUT FORMAT:
Provide ONLY the summary text, no additional formatting, no prefix like "Summary:", no quotes.`

// GetSummarizationPrompt builds the complete summarization prompt for an article
func GetSummarizationPrompt(title, description string) string {
	return `Title: ` + title + `
Description: ` + description + `

Provide a concise 2-3 sentence summary capturing the key information.`
}
