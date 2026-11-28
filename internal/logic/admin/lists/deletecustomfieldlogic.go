package lists

import (
	"context"

	"github.com/outlet-sh/outlet/internal/access"
	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteCustomFieldLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteCustomFieldLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCustomFieldLogic {
	return &DeleteCustomFieldLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCustomFieldLogic) DeleteCustomField(req *types.DeleteCustomFieldRequest) (resp *types.Response, err error) {
	if _, err := access.RequireOwner(l.ctx, l.svcCtx.DB, access.List, req.ListId, access.Member); err != nil {
		return nil, err
	}
	if err := DeleteCustomField(l.ctx, l.svcCtx.DB, req); err != nil {
		return nil, err
	}

	return &types.Response{
		Success: true,
		Message: "Custom field deleted successfully",
	}, nil
}

// DeleteCustomField runs for a list whose brand the caller already checked: the
// admin route's signed-in person, or the MCP's email(resource: list, action: delete_field).
func DeleteCustomField(ctx context.Context, store *db.Store, req *types.DeleteCustomFieldRequest) error {
	if _, err := listCustomField(ctx, store, req.ListId, req.FieldId); err != nil {
		return err
	}
	if err := store.DeleteCustomField(ctx, req.FieldId); err != nil {
		logx.WithContext(ctx).Errorf("Failed to delete custom field %s: %v", req.FieldId, err)
		return err
	}
	return nil
}
