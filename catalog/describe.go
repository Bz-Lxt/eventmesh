package catalog

func DescribeStatus(status string) string {
	switch status {
	case "pending":
		return "待投递"
	case "sent":
		return "已投递"
	case "acked":
		return "已确认"
	case "failed":
		return "投递失败"
	case "dead":
		return "死信"
	default:
		return status
	}
}

func DescribeOp(op string) string {
	switch op {
	case "publish":
		return "发布"
	case "bind":
		return "登记路由"
	case "ack":
		return "确认投递"
	case "retry":
		return "重试"
	case "deliver":
		return "投递"
	case "dead":
		return "死信"
	default:
		return op
	}
}

func Severity(status string) int {
	switch status {
	case "dead":
		return 3
	case "failed":
		return 2
	case "pending":
		return 1
	default:
		return 0
	}
}
