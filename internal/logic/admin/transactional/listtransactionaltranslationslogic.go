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

type ListTransactionalTranslationsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListTransactionalTranslationsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTransactionalTranslationsLogic {
	return &ListTransactionalTranslationsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTransactionalTranslationsLogic) ListTransactionalTranslations(req *types.ListTranslationsRequest) (resp *types.ListTranslationsResponse, err error) {
	orgID, err := access.RequireBrand(l.ctx, l.svcCtx.DB, access.Member)
	if err != nil {
		return nil, err
	}
	template, err := l.svcCtx.DB.GetTransactionalEmail(l.ctx, db.GetTransactionalEmailParams{ID: req.Id, OrgID: orgID})
	if err != nil {
		return nil, errorx.NewNotFoundError("transactional email not found")
	}
	master := email.TransactionalContent(template)
	return translations.List(l.ctx, l.svcCtx.DB, email.TransactionalTranslation, req.Id, master)
}
