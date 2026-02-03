package v1

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/hay-kot/httpkit/server"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// HandleMaintenancePlanCreate godoc
//
//	@Summary	Create Maintenance Plan
//	@Tags		Maintenance
//	@Produce	json
//	@Param		id		path		string						true	"Item ID"
//	@Param		payload	body		repo.MaintenancePlanCreate	true	"Plan Data"
//	@Success	201		{object}	repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanCreate() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID, body repo.MaintenancePlanCreate) (repo.MaintenancePlan, error) {
		auth := services.NewContext(r.Context())
		return ctrl.svc.MaintenancePlan.CreateWithFirstEntry(auth, itemID, body)
	}

	return adapters.ActionID("id", fn, http.StatusCreated)
}

// HandleMaintenancePlansGetAll godoc
//
//	@Summary	Get All Maintenance Plans for Item
//	@Tags		Maintenance
//	@Produce	json
//	@Param		id	path		string	true	"Item ID"
//	@Success	200	{array}		repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlansGetAll() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID) ([]repo.MaintenancePlan, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.MaintenancePlans.GetByItemID(auth, auth.GID, itemID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleMaintenancePlanGet godoc
//
//	@Summary	Get Maintenance Plan
//	@Tags		Maintenance
//	@Produce	json
//	@Param		id		path		string	true	"Item ID"
//	@Param		planId	path		string	true	"Plan ID"
//	@Success	200		{object}	repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans/{planId} [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanGet() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		auth := services.NewContext(r.Context())

		planID, err := adapters.RouteUUID(r, "planId")
		if err != nil {
			return err
		}

		plan, err := ctrl.repo.MaintenancePlans.GetOne(auth, auth.GID, planID)
		if err != nil {
			return err
		}

		return server.JSON(w, http.StatusOK, plan)
	}
}

// HandleMaintenancePlanUpdate godoc
//
//	@Summary	Update Maintenance Plan
//	@Tags		Maintenance
//	@Produce	json
//	@Param		id		path		string						true	"Item ID"
//	@Param		planId	path		string						true	"Plan ID"
//	@Param		payload	body		repo.MaintenancePlanUpdate	true	"Plan Data"
//	@Success	200		{object}	repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans/{planId} [PATCH]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanUpdate() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		auth := services.NewContext(r.Context())

		planID, err := adapters.RouteUUID(r, "planId")
		if err != nil {
			return err
		}

		body, err := adapters.DecodeBody[repo.MaintenancePlanUpdate](r)
		if err != nil {
			return err
		}

		plan, err := ctrl.repo.MaintenancePlans.Update(auth, auth.GID, planID, body)
		if err != nil {
			return err
		}

		return server.JSON(w, http.StatusOK, plan)
	}
}

// HandleMaintenancePlanDelete godoc
//
//	@Summary	Delete Maintenance Plan
//	@Tags		Maintenance
//	@Produce	json
//	@Param		id		path	string	true	"Item ID"
//	@Param		planId	path	string	true	"Plan ID"
//	@Success	204
//	@Router		/v1/items/{id}/maintenance/plans/{planId} [DELETE]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanDelete() errchain.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		auth := services.NewContext(r.Context())

		planID, err := adapters.RouteUUID(r, "planId")
		if err != nil {
			return err
		}

		err = ctrl.repo.MaintenancePlans.Delete(auth, auth.GID, planID)
		if err != nil {
			return err
		}

		return server.JSON(w, http.StatusNoContent, nil)
	}
}
