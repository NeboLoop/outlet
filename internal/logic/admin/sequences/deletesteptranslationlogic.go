package sequences

import (
	"context"

	"github.com/outlet-sh/outlet/internal/access"
	"github.com/outlet-sh/outlet/internal/logic/admin/translations"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteStepTranslationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteStepTranslationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteStepTranslationLogic {
	return &DeleteStepTranslationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteStepTranslationLogic) DeleteStepTranslation(req *types.TranslationRequest) (resp *types.Response, err error) {
	if _, err := access.RequireOwner(l.ctx, l.svcCtx.DB, access.Template, req.Id, access.Member); err != nil {
		return nil, err
	}
	return translations.Delete(l.ctx, l.svcCtx.DB, email.StepTranslation, req.Id, req.Language)
}
