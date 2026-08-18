package event

const (
	KindPublish  = "publish"
	KindBind     = "bind"
	KindAck      = "ack"
	KindRetry    = "retry"
	KindDead     = "dead"
	KindDeliver  = "deliver"
)

func IsTerminal(kind string) bool {
	switch kind {
	case KindDead:
		return true
	default:
		return false
	}
}

func Describe(kind string) string {
	switch kind {
	case KindPublish:
		return "发布"
	case KindBind:
		return "登记路由"
	case KindAck:
		return "确认投递"
	case KindRetry:
		return "重试"
	case KindDead:
		return "死信"
	case KindDeliver:
		return "投递"
	default:
		return kind
	}
}
