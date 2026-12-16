package constants

import "time"

const (
	TransactionTimeOut         = 5 * time.Second // Timeout for the database work of one request
	ContextAdminID             = "adminID"
	ContextUserID              = "ID"
	ContextAdminPrivilegeGroup = "privilegeGroup"
	AccessTTL                  = 15 * time.Minute
	RefreshTTL                 = 30 * 24 * time.Hour
)
