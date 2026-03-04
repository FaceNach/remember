package services

type ServiceError struct {
	Code    int    //HTTP status
	Message string //Msg for the user
	Err     error  //Intern error
}

func NewServiceError(code int, message string, err error) *ServiceError {
	return &ServiceError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}


