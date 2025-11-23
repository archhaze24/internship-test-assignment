package service

import "internship-test-assignment/internal/domain"

//goland:noinspection GoNameStartsWithPackageName
type ServiceError struct {
	Code    domain.ErrorCode
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
