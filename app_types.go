package main

// InstanceState is the unified UI model for a publisher or consumer.
type InstanceState struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Role        string  `json:"role"` // "publisher" | "consumer"
	State       string  `json:"state"`
	Mode        string  `json:"mode"`
	Topic       string  `json:"topic"`
	ConfigRate  int     `json:"configRate"`
	Msgs        int64   `json:"msgs"`
	Bytes       int64   `json:"bytes"`
	Errors      int64   `json:"errors"`
	CurrentRate float64 `json:"currentRate"`
	UptimeSec   float64 `json:"uptimeSec"`
}

type GlobalState struct {
	TotalSent        int64   `json:"totalSent"`
	TotalRecv        int64   `json:"totalRecv"`
	BytesSent        int64   `json:"bytesSent"`
	BytesRecv        int64   `json:"bytesRecv"`
	ActivePublishers int     `json:"activePublishers"`
	ActiveConsumers  int     `json:"activeConsumers"`
	TotalErrors      int64   `json:"totalErrors"`
	AggRate          float64 `json:"aggRate"`
	UptimeSec        float64 `json:"uptimeSec"`
}

type DashboardState struct {
	Publishers []InstanceState `json:"publishers"`
	Consumers  []InstanceState `json:"consumers"`
	Global     GlobalState     `json:"global"`
}

type AddPublisherRequest struct {
	Conn           ConnInput `json:"conn"`
	Name           string    `json:"name"`
	Topic          string    `json:"topic"`
	Mode           string    `json:"mode"` // "fixed" | "random"
	RateMsgsPerSec int       `json:"rateMsgsPerSec"`
	FixedPayload   string    `json:"fixedPayload"`
	MinSize        int       `json:"minSize"`
	MaxSize        int       `json:"maxSize"`
}

type AddConsumerRequest struct {
	Conn  ConnInput `json:"conn"`
	Name  string    `json:"name"`
	Topic string    `json:"topic"`
}

type ConnInput struct {
	Host       string `json:"host"`
	VPN        string `json:"vpn"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	ClientName string `json:"clientName"`
}
