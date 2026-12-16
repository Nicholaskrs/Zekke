package api

type HealthCheckReq struct{}

type HealthCheckResp struct {
	Health *Health `json:"health"`
}
