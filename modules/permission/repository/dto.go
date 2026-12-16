package permission

import (
	"template-go/base/dto"
)

type FilterPrivilegeGroup struct {
	dto.PaginateIn
	CodeStartWith string
}

type FilterPrivilegeGroupPrivilege struct {
	dto.PaginateIn
	PrivilegeGroup string
}
