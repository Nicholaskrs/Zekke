package user

import "template-go/base/dto"

type FilterUser struct {
	dto.PaginateIn
	Role      string
	IsDeleted bool
}
