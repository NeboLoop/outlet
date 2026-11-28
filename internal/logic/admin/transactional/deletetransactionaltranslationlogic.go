package transactional

import (
	"context"

	"github.com/outlet-sh/outlet/internal/access"
	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/errorx"
	"github.com/outlet-sh/outlet/internal/logic/admin/translations"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteTransactionalTranslationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteTransactionalTranslationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTransactionalTranslationLogic {
	return &DeleteTransactionalTranslationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTransactionalTranslationLogic) DeleteTransactionalTranslation(req *types.TranslationRequest) (resp *types.Response, err error) {
	orgID, err := access.RequireBrand(l.ctx, l.svcCtx.DB, access.Member)
	if err != nil {
		return nil, err
	}
	if _, err := l.svcCtx.DB.GetTransactionalEmail(l.ctx, db.GetTransactionalEmailParams{ID: req.Id, OrgID: orgID}); err != nil {
		return nil, errorx.NewNotFoundError("transactional email not found")
	}
	return translations.Delete(l.ctx, l.svcCtx.DB, email.TransactionalTranslation, req.Id, req.Language)
}
