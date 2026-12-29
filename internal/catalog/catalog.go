package catalog

// FieldSchema describes a configurable property rendered in the frontend Inspector.
type FieldSchema struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"` // string | textarea | number | boolean | select | simple | branches
	Required    bool     `json:"required,omitempty"`
	Default     any      `json:"default,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Description string   `json:"description,omitempty"`
	Options     []string `json:"options,omitempty"`
}

// ComponentSpec describes a Siroq / GoCamel endpoint component.
type ComponentSpec struct {
	Scheme      string        `json:"scheme"`
	Name        string        `json:"name"`
	Category    string        `json:"category"` // core | messaging | ai | storage | network | generic
	Description string        `json:"description"`
	CanConsume  bool          `json:"canConsume"`
	CanProduce  bool          `json:"canProduce"`
	Core        bool          `json:"core"`
	URIExample  string        `json:"uriExample"`
	Fields      []FieldSchema `json:"fields"`
}

// EIPSpec describes an Enterprise Integration Pattern node in the palette.
type EIPSpec struct {
	Type        string        `json:"type"`
	Name        string        `json:"name"`
	Category    string        `json:"category"` // routing | transformation | control | dataformat | custom | observability
	Description string        `json:"description"`
	Color       string        `json:"color"`
	Fields      []FieldSchema `json:"fields"`
}

// Catalog is the complete schema returned by GET /api/catalog.
type Catalog struct {
	Components []ComponentSpec `json:"components"`
	EIPs       []EIPSpec       `json:"eips"`
}

// DefaultCatalog returns the Siroq Studio catalog of built-in & batteries-included GoCamel components and EIPs.
func DefaultCatalog() Catalog {
	return Catalog{
		Components: []ComponentSpec{
			// --- Primary Siroq Messaging & Core components ---
			{
				Scheme:      "nats-js",
				Name:        "NATS JetStream",
				Category:    "messaging",
				Description: "Durable JetStream Pull consumers and producers (auto-bound to Siroq engine NATS connection).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "nats-js:siroq.msg.my-mediation.in?stream=SIROQ_MSG&durable=my-mediation-worker&maxDeliver=3&dlqSubject=siroq.dlq.my-mediation.main&dlqStream=SIROQ_DLQ",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "nats-js:siroq.msg.my-mediation.out?stream=SIROQ_MSG", Placeholder: "nats-js:siroq.msg.<mediation>.in?stream=SIROQ_MSG"},
				},
			},
			{
				Scheme:      "nats",
				Name:        "NATS Core",
				Category:    "messaging",
				Description: "Publish and subscribe to NATS Core subjects (auto-bound to Siroq engine NATS connection).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "nats:siroq.events.created",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "nats:events", Placeholder: "nats:subject"},
				},
			},
			{
				Scheme:      "direct",
				Name:        "Direct",
				Category:    "core",
				Description: "Synchronous in-memory invocation between routes in the same mediation.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "direct:orders",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "direct:start", Placeholder: "direct:my-route"},
				},
			},
			{
				Scheme:      "seda",
				Name:        "SEDA",
				Category:    "core",
				Description: "Asynchronous in-memory queue with configurable worker pool.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "seda:jobs?concurrentConsumers=4&size=100",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "seda:queue", Placeholder: "seda:jobs?concurrentConsumers=2"},
				},
			},
			{
				Scheme:      "chan",
				Name:        "Go Channel",
				Category:    "core",
				Description: "Direct Go channel bridge for in-process message passing.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "chan:events?bufferSize=64",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "chan:events", Placeholder: "chan:events?bufferSize=64"},
				},
			},
			{
				Scheme:      "timer",
				Name:        "Timer",
				Category:    "core",
				Description: "Periodically generates exchanges on a fixed interval (auto-triggers Siroq singleton election).",
				CanConsume:  true,
				CanProduce:  false,
				Core:        true,
				URIExample:  "timer:tick?period=5s&repeatCount=0",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "timer:tick?period=5s", Placeholder: "timer:tick?period=5s"},
				},
			},
			{
				Scheme:      "cron",
				Name:        "Cron",
				Category:    "core",
				Description: "Trigger routes on cron schedules (auto-triggers Siroq singleton election).",
				CanConsume:  true,
				CanProduce:  false,
				Core:        true,
				URIExample:  "cron:nightly?schedule=0 0 * * *",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "cron:job?schedule=*/5 * * * *", Placeholder: "cron:name?schedule=..."},
				},
			},
			{
				Scheme:      "http",
				Name:        "HTTP / HTTPS",
				Category:    "network",
				Description: "Expose HTTP webhook endpoints (consumer) or call REST APIs (producer; override method via CamelHttpMethod header).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "https://api.example.com/v1/items",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "{{prop:api.url}}", Placeholder: "https://api.example.com/v1/items or {{prop:api.url}}"},
				},
			},
			{
				Scheme:      "file",
				Name:        "File",
				Category:    "storage",
				Description: "Watch directories for incoming files or write payloads to disk (auto-triggers Siroq singleton election).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "file:{{prop:input.dir}}?move=.done&moveFailed=.error&readLock=changed",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "file:{{prop:input.dir}}?move=.done", Placeholder: "file:{{prop:input.dir}}?include=*.xml"},
				},
			},
			{
				Scheme:      "sql",
				Name:        "SQL",
				Category:    "storage",
				Description: "Execute parameterized SQL queries or poll database tables.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "sql:SELECT * FROM orders WHERE status = :#status?dataSource={{prop:db.dsn}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "sql:SELECT 1", Placeholder: "sql:SELECT * FROM table"},
				},
			},
			{
				Scheme:      "sql-stored",
				Name:        "SQL Stored",
				Category:    "storage",
				Description: "Invoke database stored procedures.",
				CanConsume:  false,
				CanProduce:  true,
				Core:        true,
				URIExample:  "sql-stored:PROCESS_ORDER(VARCHAR ${header.orderId})",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "sql-stored:MY_PROC()", Placeholder: "sql-stored:PROC_NAME(...)"},
				},
			},
			{
				Scheme:      "template",
				Name:        "Go Template",
				Category:    "core",
				Description: "Render Go text/html templates materialized in {{bundle.dir}}/templates/.",
				CanConsume:  false,
				CanProduce:  true,
				Core:        true,
				URIExample:  "template:{{bundle.dir}}/templates/order.tmpl",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "template:{{bundle.dir}}/templates/email.tmpl", Placeholder: "template:{{bundle.dir}}/templates/file.tmpl"},
				},
			},
			{
				Scheme:      "validator",
				Name:        "XSD Validator",
				Category:    "core",
				Description: "Validate XML payloads against an XSD schema materialized in {{bundle.dir}}/schemas/.",
				CanConsume:  false,
				CanProduce:  true,
				Core:        true,
				URIExample:  "validator:{{bundle.dir}}/schemas/order.xsd",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "validator:{{bundle.dir}}/schemas/order.xsd", Placeholder: "validator:{{bundle.dir}}/schemas/file.xsd"},
				},
			},
			{
				Scheme:      "net",
				Name:        "Net (TCP/UDP)",
				Category:    "network",
				Description: "Raw TCP/UDP socket server and client endpoints.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        true,
				URIExample:  "net:tcp://0.0.0.0:9000",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "net:tcp://127.0.0.1:9000", Placeholder: "net:tcp://host:port"},
				},
			},
			{
				Scheme:      "kafka",
				Name:        "Kafka",
				Category:    "messaging",
				Description: "Consume from and produce to Apache Kafka topics.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "kafka:orders?brokers={{prop:kafka.brokers}}&groupId=order-router",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "kafka:orders?brokers={{prop:kafka.brokers}}", Placeholder: "kafka:topic?brokers=..."},
				},
			},
			{
				Scheme:      "stomp",
				Name:        "STOMP",
				Category:    "messaging",
				Description: "Connect to ActiveMQ / RabbitMQ / STOMP brokers.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "stomp:queue:/queue/orders?brokerURL={{prop:stomp.url}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "stomp:queue:/queue/orders?brokerURL={{prop:stomp.url}}", Placeholder: "stomp:queue:/queue/name?brokerURL=..."},
				},
			},
			{
				Scheme:      "redis",
				Name:        "Redis",
				Category:    "storage",
				Description: "Interact with Redis keys, lists, streams, and Pub/Sub.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "redis://{{prop:redis.host}}?command=SET",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "redis://{{prop:redis.host}}", Placeholder: "redis://host:6379"},
				},
			},
			{
				Scheme:      "mongodb",
				Name:        "MongoDB",
				Category:    "storage",
				Description: "Read, insert, update, and watch MongoDB collections.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "mongodb:{{prop:mongo.uri}}?database=app&collection=orders&operation=insert",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "mongodb:{{prop:mongo.uri}}?database=app&collection=items", Placeholder: "mongodb:uri?database=...&collection=..."},
				},
			},
			{
				Scheme:      "sftp",
				Name:        "SFTP / FTP",
				Category:    "storage",
				Description: "Poll or upload files over SFTP/FTP (auto-triggers Siroq singleton election).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "sftp://{{prop:sftp.host}}/inbox?username={{prop:sftp.user}}&password={{secret:sftp.pass}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "sftp://{{prop:sftp.host}}/inbox", Placeholder: "sftp://host/path?username=..."},
				},
			},
			{
				Scheme:      "smb",
				Name:        "SMB / CIFS",
				Category:    "storage",
				Description: "Poll or write files on SMB/Windows network shares (auto-triggers Siroq singleton election).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "smb://{{prop:smb.host}}/share/inbox?username={{prop:smb.user}}&password={{secret:smb.pass}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "smb://{{prop:smb.host}}/share", Placeholder: "smb://host/share/dir"},
				},
			},
			{
				Scheme:      "mail",
				Name:        "Mail (SMTP/IMAP)",
				Category:    "messaging",
				Description: "Send emails via SMTP/SMTPS or poll mailboxes via IMAP/POP3.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "smtps://{{prop:smtp.host}}:465?username={{prop:smtp.user}}&password={{secret:smtp.pass}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "smtps://{{prop:smtp.host}}:465", Placeholder: "smtps://host:465?... or imaps://host:993?..."},
				},
			},
			{
				Scheme:      "grpc",
				Name:        "gRPC",
				Category:    "network",
				Description: "Invoke or expose gRPC services.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "grpc://{{prop:grpc.host}}/pkg.Service?method=Process",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "grpc://{{prop:grpc.host}}/pkg.Service", Placeholder: "grpc://host:port/service"},
				},
			},
			{
				Scheme:      "webex",
				Name:        "Cisco Webex",
				Category:    "messaging",
				Description: "Cisco Webex bot consumer (Mercury WebSocket) and producer (REST).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "webex:bot?token={{secret:webex.token}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "webex:bot?token={{secret:webex.token}}", Placeholder: "webex:bot?token={{secret:webex.token}}"},
				},
			},
			{
				Scheme:      "telegram",
				Name:        "Telegram",
				Category:    "messaging",
				Description: "Consume updates or send messages via the Telegram Bot API.",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "telegram:bots?authorizationToken={{secret:telegram.token}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "telegram:bots?authorizationToken={{secret:telegram.token}}", Placeholder: "telegram:bots?authorizationToken=..."},
				},
			},
			{
				Scheme:      "openai",
				Name:        "OpenAI",
				Category:    "ai",
				Description: "Send prompts to OpenAI Chat Completions and compatible endpoints.",
				CanConsume:  false,
				CanProduce:  true,
				Core:        false,
				URIExample:  "openai:chat?model=gpt-4o-mini&apiKey={{secret:openai.apiKey}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "openai:chat?model=gpt-4o-mini&apiKey={{secret:openai.apiKey}}", Placeholder: "openai:chat?model=..."},
				},
			},
			{
				Scheme:      "anthropic",
				Name:        "Anthropic (Claude)",
				Category:    "ai",
				Description: "Invoke Claude Messages API for classification, extraction, or summarization.",
				CanConsume:  false,
				CanProduce:  true,
				Core:        false,
				URIExample:  "anthropic:messages?model=claude-sonnet-4-5&apiKey={{secret:anthropic.apiKey}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "anthropic:messages?model=claude-sonnet-4-5&apiKey={{secret:anthropic.apiKey}}", Placeholder: "anthropic:messages?model=..."},
				},
			},
			{
				Scheme:      "ollama",
				Name:        "Ollama (Local LLM)",
				Category:    "ai",
				Description: "Run local LLMs via Ollama for private inference in mediation flows.",
				CanConsume:  false,
				CanProduce:  true,
				Core:        false,
				URIExample:  "ollama:chat?model=llama3.2&host={{prop:ollama.host:http://localhost:11434}}",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "ollama:chat?model=llama3.2", Placeholder: "ollama:chat?model=..."},
				},
			},
			{
				Scheme:      "exec",
				Name:        "Exec",
				Category:    "core",
				Description: "Execute trusted local system commands (disabled by default in Siroq unless --allow-exec).",
				CanConsume:  false,
				CanProduce:  true,
				Core:        false,
				URIExample:  "exec:echo?args=hello",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "exec:echo", Placeholder: "exec:command?args=..."},
				},
			},
			{
				Scheme:      "generic",
				Name:        "Custom URI Endpoint",
				Category:    "generic",
				Description: "Connect to any GoCamel component URI (ftp, ftps, imap, pop3, jev, mock...).",
				CanConsume:  true,
				CanProduce:  true,
				Core:        false,
				URIExample:  "direct:custom",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Endpoint URI", Type: "string", Required: true, Default: "", Placeholder: "scheme:path?param=value"},
				},
			},
		},
		EIPs: []EIPSpec{
			{
				Type:        "eip.script",
				Name:        "Siroq JS Script",
				Category:    "custom",
				Description: "Invoke a sandboxed goja JavaScript processor from scripts/<name>.js (process ref: script:<name>).",
				Color:       "#eab308",
				Fields: []FieldSchema{
					{Key: "script", Label: "Script Name (without .js)", Type: "string", Required: true, Default: "transform", Placeholder: "classify"},
				},
			},
			{
				Type:        "eip.choice",
				Name:        "Choice (Router)",
				Category:    "routing",
				Description: "Content-based router with When predicates and an optional Otherwise branch.",
				Color:       "#d97706",
				Fields: []FieldSchema{
					{Key: "branches", Label: "Routing Branches", Type: "branches", Required: true},
				},
			},
			{
				Type:        "eip.aggregate",
				Name:        "Aggregate",
				Category:    "routing",
				Description: "Correlate and aggregate related exchanges (supports Siroq nats-kv persistent repository and built-in strategies).",
				Color:       "#f97316",
				Fields: []FieldSchema{
					{Key: "correlationExpression", Label: "Correlation Expression (Simple)", Type: "simple", Required: true, Default: "${header.correlationId}", Placeholder: "${header.X-Scan-Key}"},
					{Key: "completionSize", Label: "Completion Size", Type: "number", Default: 2},
					{Key: "completionTimeout", Label: "Completion Timeout", Type: "string", Default: "30s", Placeholder: "5m or {{prop:timeout:5m}}"},
					{Key: "aggregationStrategy", Label: "Aggregation Strategy", Type: "select", Default: "groupedBody", Options: []string{"groupedBody", "groupedMessage", "useLatest", "useOriginal", "stringConcat"}},
					{Key: "aggregationRepository", Label: "Aggregation Repository", Type: "select", Default: "memory", Options: []string{"memory", "nats-kv"}},
				},
			},
			{
				Type:        "eip.setBody",
				Name:        "Set Body",
				Category:    "transformation",
				Description: "Replace the message body with a static value or Simple Language expression.",
				Color:       "#0ea5e9",
				Fields: []FieldSchema{
					{Key: "simple", Label: "Use Simple Language", Type: "boolean", Default: true},
					{Key: "expression", Label: "Body / Expression", Type: "simple", Required: true, Default: "${body}", Placeholder: "Hello ${header.user}: ${body}"},
				},
			},
			{
				Type:        "eip.setHeader",
				Name:        "Set Header",
				Category:    "transformation",
				Description: "Set a message header using a static value or Simple Language expression.",
				Color:       "#0284c7",
				Fields: []FieldSchema{
					{Key: "name", Label: "Header Name", Type: "string", Required: true, Default: "X-Custom", Placeholder: "X-Correlation-Id"},
					{Key: "simple", Label: "Use Simple Language", Type: "boolean", Default: false},
					{Key: "expression", Label: "Value / Expression", Type: "simple", Required: true, Default: "", Placeholder: "${header.source} or Bearer {{secret:api.token}}"},
				},
			},
			{
				Type:        "eip.removeHeader",
				Name:        "Remove Header",
				Category:    "transformation",
				Description: "Remove a message header from the exchange.",
				Color:       "#0369a1",
				Fields: []FieldSchema{
					{Key: "name", Label: "Header Name", Type: "string", Required: true, Default: "Authorization", Placeholder: "X-Temp-Header"},
				},
			},
			{
				Type:        "eip.setProperty",
				Name:        "Set Property",
				Category:    "transformation",
				Description: "Set an exchange-scoped property using a static value or Simple Language expression.",
				Color:       "#0284c7",
				Fields: []FieldSchema{
					{Key: "name", Label: "Property Name", Type: "string", Required: true, Default: "originalId", Placeholder: "traceFlag"},
					{Key: "simple", Label: "Use Simple Language", Type: "boolean", Default: true},
					{Key: "expression", Label: "Value / Expression", Type: "simple", Required: true, Default: "${header.id}", Placeholder: "${body}"},
				},
			},
			{
				Type:        "eip.removeProperty",
				Name:        "Remove Property",
				Category:    "transformation",
				Description: "Remove an exchange-scoped property.",
				Color:       "#0369a1",
				Fields: []FieldSchema{
					{Key: "name", Label: "Property Name", Type: "string", Required: true, Default: "tempProp", Placeholder: "tempProp"},
				},
			},
			{
				Type:        "eip.transform",
				Name:        "Transform (Simple)",
				Category:    "transformation",
				Description: "Transform the message body using a Simple Language expression.",
				Color:       "#06b6d4",
				Fields: []FieldSchema{
					{Key: "expression", Label: "Simple Expression", Type: "simple", Required: true, Default: "${body}", Placeholder: "${body.toUpperCase()}"},
				},
			},
			{
				Type:        "eip.filter",
				Name:        "Filter",
				Category:    "routing",
				Description: "Drop exchanges that do not satisfy a Simple Language or XPath predicate.",
				Color:       "#f59e0b",
				Fields: []FieldSchema{
					{Key: "expression", Label: "Predicate (Simple / XPath)", Type: "simple", Required: true, Default: "${body != ''}", Placeholder: "${header.type == 'order'}"},
				},
			},
			{
				Type:        "eip.split",
				Name:        "Split",
				Category:    "routing",
				Description: "Split a message into parts by delimiter (tokenize), XPath, or Simple expression.",
				Color:       "#f59e0b",
				Fields: []FieldSchema{
					{Key: "mode", Label: "Split Mode", Type: "select", Required: true, Default: "tokenize", Options: []string{"tokenize", "simple", "xpath"}},
					{Key: "expression", Label: "Expression / Token", Type: "simple", Required: true, Default: "\n", Placeholder: ", or ${body} or /orders/item"},
				},
			},
			{
				Type:        "eip.validate",
				Name:        "Validate",
				Category:    "control",
				Description: "Assert a Simple Language or XPath 1.0 predicate; fails the exchange if false.",
				Color:       "#10b981",
				Fields: []FieldSchema{
					{Key: "expression", Label: "Predicate (Simple / XPath)", Type: "simple", Required: true, Default: "${body != ''}", Placeholder: "${header.id != ''} or ${xpath:/order/@id}"},
				},
			},
			{
				Type:        "eip.validateXSD",
				Name:        "Validate XSD",
				Category:    "control",
				Description: "Validate an XML message body against an XSD schema file.",
				Color:       "#059669",
				Fields: []FieldSchema{
					{Key: "schemaPath", Label: "XSD Schema Path", Type: "string", Required: true, Default: "{{bundle.dir}}/schemas/order.xsd", Placeholder: "{{bundle.dir}}/schemas/order.xsd"},
				},
			},
			{
				Type:        "eip.toD",
				Name:        "Dynamic To (ToD)",
				Category:    "routing",
				Description: "Send the exchange to a dynamically computed URI template.",
				Color:       "#8b5cf6",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Dynamic URI Template", Type: "simple", Required: true, Default: "direct:${header.target}", Placeholder: "direct:${header.destination}"},
				},
			},
			{
				Type:        "eip.wireTap",
				Name:        "Wire Tap",
				Category:    "routing",
				Description: "Asynchronously send a copy of the exchange to an audit or side-channel endpoint.",
				Color:       "#a855f7",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Tap Endpoint URI", Type: "string", Required: true, Default: "direct:audit", Placeholder: "direct:audit"},
				},
			},
			{
				Type:        "eip.enrich",
				Name:        "Enrich",
				Category:    "transformation",
				Description: "Call an external endpoint and merge/replace the body with its response.",
				Color:       "#14b8a6",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Enrich Endpoint URI", Type: "string", Required: true, Default: "direct:lookup", Placeholder: "https://api.example.com/enrich or {{prop:api.url}}"},
				},
			},
			{
				Type:        "eip.pollEnrich",
				Name:        "Poll Enrich",
				Category:    "transformation",
				Description: "Poll a resource endpoint to enrich the current exchange.",
				Color:       "#0d9488",
				Fields: []FieldSchema{
					{Key: "uri", Label: "Poll Endpoint URI", Type: "string", Required: true, Default: "file:{{prop:ref.dir}}?noop=true", Placeholder: "file:... or nats:..."},
				},
			},
			{
				Type:        "eip.delay",
				Name:        "Delay",
				Category:    "control",
				Description: "Pause exchange processing for a fixed duration.",
				Color:       "#64748b",
				Fields: []FieldSchema{
					{Key: "duration", Label: "Duration", Type: "string", Required: true, Default: "500ms", Placeholder: "500ms, 2s"},
				},
			},
			{
				Type:        "eip.throttle",
				Name:        "Throttle",
				Category:    "control",
				Description: "Rate-limit exchanges to at most maxRequests per period.",
				Color:       "#475569",
				Fields: []FieldSchema{
					{Key: "maxRequests", Label: "Max Requests", Type: "number", Required: true, Default: 10},
					{Key: "period", Label: "Period", Type: "string", Required: true, Default: "1s", Placeholder: "1s, 1m"},
				},
			},
			{
				Type:        "eip.stop",
				Name:        "Stop",
				Category:    "control",
				Description: "Halt further route processing cleanly without error (status: STOPPED).",
				Color:       "#64748b",
				Fields:      []FieldSchema{},
			},
			{
				Type:        "eip.marshal",
				Name:        "Marshal",
				Category:    "dataformat",
				Description: "Serialize the message body using a GoCamel DataFormat.",
				Color:       "#10b981",
				Fields: []FieldSchema{
					{Key: "format", Label: "Data Format", Type: "select", Required: true, Default: "json", Options: []string{"json", "xml", "csv", "rss", "zip", "targz"}},
				},
			},
			{
				Type:        "eip.unmarshal",
				Name:        "Unmarshal",
				Category:    "dataformat",
				Description: "Deserialize the message body using a GoCamel DataFormat.",
				Color:       "#059669",
				Fields: []FieldSchema{
					{Key: "format", Label: "Data Format", Type: "select", Required: true, Default: "json", Options: []string{"json", "xml", "csv", "rss", "zip", "targz"}},
				},
			},
			{
				Type:        "eip.log",
				Name:        "Log",
				Category:    "observability",
				Description: "Emit a structured log entry (static or Simple Language template).",
				Color:       "#6366f1",
				Fields: []FieldSchema{
					{Key: "simple", Label: "Use Simple Language", Type: "boolean", Default: true},
					{Key: "message", Label: "Log Message", Type: "simple", Required: true, Default: "Exchange body: ${body}", Placeholder: "Processing ${header.id}: ${body}"},
				},
			},
			{
				Type:        "eip.processRef",
				Name:        "Processor Ref",
				Category:    "custom",
				Description: "Invoke a named processor registered in the Siroq/GoCamel registry.",
				Color:       "#ec4899",
				Fields: []FieldSchema{
					{Key: "ref", Label: "Processor Ref Name", Type: "string", Required: true, Default: "myProcessor", Placeholder: "script:enrich or customRef"},
				},
			},
			{
				Type:        "eip.rawStep",
				Name:        "Raw YAML Step",
				Category:    "custom",
				Description: "Arbitrary GoCamel YAML DSL step (doTry, circuitBreaker, saga, multicast, loop, claimCheck...). Preserved verbatim on round-trip.",
				Color:       "#64748b",
				Fields: []FieldSchema{
					{Key: "yaml", Label: "YAML Step Definition", Type: "textarea", Required: true, Default: "stop: {}", Placeholder: "doTry:\n  steps: ..."},
				},
			},
		},
	}
}
