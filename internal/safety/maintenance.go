package safety

import (
	"errors"

	"elevgroup/internal/store"
)

func (s *Service) MaintenanceStart(carID, workOrderID string) error {
	wo := store.WorkOrder{
		ID:       workOrderID,
		CarID:    carID,
		Status:   store.StatusOpen,
		OpenedAt: s.clock(),
	}
	if err := s.stores.SaveWorkOrder(wo); err != nil {
		return err
	}
	if err := s.EnterInspection(carID); err != nil {
		return err
	}
	s.ApplyLockout(carID)
	if s.auditor != nil {
		s.auditor.Record("", "maintenance.start", carID, workOrderID)
	}
	return nil
}

func (s *Service) MaintenanceClose(carID, workOrderID string) error {
	if _, ok := s.stores.LookupWorkOrder(workOrderID); !ok {
		return errors.New("work order not found")
	}
	wo, err := s.stores.CloseWorkOrder(workOrderID)
	if err != nil {
		return err
	}
	if wo.Status == store.StatusClosed {
		s.ReleaseLockout(carID)
	}
	if err := s.ExitInspection(carID); err != nil {
		return err
	}
	if s.auditor != nil {
		s.auditor.Record("", "maintenance.close", carID, workOrderID)
	}
	return nil
}
