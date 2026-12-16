package api

import "template-go/api"

type CreatePrivilegeGroupReq struct {
	PrivilegeGroup string `json:"privilege_group" binding:"required,max=255"`
	Description    string `json:"description" binding:"max=255"`
}
type CreatePrivilegeGroupResp struct {
}

type AssignPrivilegeToGroupReq struct {
	PrivilegeGroup string `json:"privilege_group" binding:"required,max=255"`
	PrivilegeCode  string `json:"privilege_code" binding:"required,max=255"`
}
type AssignPrivilegeToGroupResp struct {
}

type AssignAdminUserToPrivilegeGroupReq struct {
	TargetUserID      int    `json:"target_user_id" binding:"required,min=1"`
	NewPrivilegeGroup string `json:"new_privilege_group" binding:"required,max=255"`
}
type AssignAdminUserToPrivilegeGroupResp struct{}

type FilterAdminGroupReq struct {
	api.PaginateRequest
}

type FilterAdminGroupResp struct {
	PrivilegeGroups []*PrivilegeGroup `json:"privilege_groups"`
	api.PaginationMeta
}

type FilterPrivilegeGroupPrivilegesReq struct {
	api.PaginateRequest
	PrivilegeGroup string `json:"privilege_group" binding:"required,max=255"`
}

type FilterPrivilegeGroupPrivilegesResp struct {
	Privileges []*PrivilegeGroupPrivilege `json:"privilege"`
	api.PaginationMeta
}
