package service

import (
	"database/sql"
	"fmt"
	"time"

	"wms-lite/internal/repository"
)

// Service encapsulates all the business logic for WMS Lite operations.
type Service struct {
	repo *repository.Repository
}

// NewService constructs a new Service instance.
