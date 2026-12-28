package constant

const (
	ConfigEnv         = "GIN_CONFIG"
	ConfigDefaultFile = "./conf/config.yaml"
	ConfigTestFile    = "./conf/config.test.yaml"
	ConfigDebugFile   = "./conf/config.debug.yaml"
	ConfigReleaseFile = "./conf/config.release.yaml"
	ConfigDevFile     = "./conf/config.dev.yaml"
	ConfigProdFile    = "./conf/config.prod.yaml"
	ConfigUatFile     = "./conf/config.uat.yaml"
)

// 日志上下文中的键
const (
	CONTEXT_KEY_TRACE               = "trace"
	CONTEXT_KEY_SPAN                = "span"
	CONTEXT_KEY_PARENT_SPAN         = "parent_span"
	CONTEXT_KEY_METHOD              = "method"
	CONTEXT_KEY_PATH                = "path"
	CONTEXT_KEY_VERSION             = "version"
	CONTEXT_KEY_PROJECT             = "project"
	CONTEXT_KEY_REQUEST_ID          = "Request-Id"
	CONTEXT_KEY_CALLER_SERVICE_NAME = "caller_service_name"
	CONTEXT_KEY_CALLER_IP           = "caller_ip"
	CONTEXT_KEY_CUSTOMLOGGER        = "customLogger"
	CONTEXT_KEY_EXECUTE_START_TIME  = "execute_start_time"
	CONTEXT_KEY_EXECUTE_DURATION    = "execute_duration"
	CONTEXT_KEY_SPAN_START_TIME     = "span_start_time"
	CONTEXT_KEY_SPAN_DURATION       = "span_duration"
	CONTEXT_KEY_NETWORK_DURATION    = "network_duration"
	CONTEXT_KEY_TENANT_ID           = "tenant_id"
)

// 日志 http 请求头中的键
const (
	HEADER_KEY_TRACE               = "trace"
	HEADER_KEY_SPAN                = "span"
	HEADER_KEY_PARENT_SPAN         = "parent_span"
	HEADER_KEY_PROJECT             = "project"
	HEADER_KEY_CALLER_SERVICE_NAME = "caller_service_name"
	HEADER_KEY_RESPONSE_TIME       = "response_time"
	HEADER_KEY_REQUEST_START_TIME  = "request_start_time"
)
