package lists

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/outlet-sh/outlet/internal/access"
	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/errorx"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCustomFieldLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateCustomFieldLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCustomFieldLogic {
	return &CreateCustomFieldLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateCustomFieldLogic) CreateCustomField(req *types.CreateCustomFieldRequest) (resp *types.CustomFieldInfo, err error) {
	listID, err := strconv.ParseInt(req.ListId, 10, 64)
	if err != nil {
		l.Errorf("Invalid list ID: %s", req.ListId)
		return nil, err
	}

	if _, err := access.RequireOwner(l.ctx, l.svcCtx.DB, access.List, strconv.FormatInt(listID, 10), access.Member); err != nil {
		return nil, err
	}
	return CreateCustomField(l.ctx, l.svcCtx.DB, req)
}

// CreateCustomField runs for a list whose brand the caller already checked: the
// admin route's signed-in person, or the MCP's email(resource: list, action: add_field).
func CreateCustomField(ctx context.Context, store *db.Store, req *types.CreateCustomFieldRequest) (*types.CustomFieldInfo, error) {
	log := logx.WithContext(ctx)
	listID, err := strconv.ParseInt(req.ListId, 10, 64)
	if err != nil {
		return nil, errorx.NewBadRequestError("Invalid list ID.")
	}

	// Normalize field key to lowercase with underscores; with no key, the name makes it
	fieldKey := strings.TrimSpace(req.FieldKey)
	if fieldKey == "" {
		fieldKey = strings.TrimSpace(req.Name)
	}
	if fieldKey == "" {
		return nil, errorx.NewBadRequestError("A custom field needs a field_key (the merge tag, such as plan for {{plan}}) or a name.")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fieldKey
	}
	fieldType := req.FieldType
	if fieldType == "" {
		fieldType = "text"
	}
	fieldKey = strings.ToLower(strings.ReplaceAll(fieldKey, " ", "_"))
	fieldKey = strings.ReplaceAll(fieldKey, "-", "_")

	// Serialize options to JSON if present
	var optionsJSON sql.NullString
	if len(req.Options) > 0 {
		optionsData, err := json.Marshal(req.Options)
		if err != nil {
			log.Errorf("Failed to marshal options: %v", err)
			return nil, err
		}
		optionsJSON = sql.NullString{String: string(optionsData), Valid: true}
	}

	var required int64 = 0
	if req.Required {
		required = 1
	}

	field, err := store.CreateCustomField(ctx, db.CreateCustomFieldParams{
		ID:           uuid.New().String(),
		ListID:       listID,
		Name:         name,
		FieldKey:     fieldKey,
		FieldType:    fieldType,
		Options:      optionsJSON,
		Required:     required,
		DefaultValue: sql.NullString{String: req.DefaultValue, Valid: req.DefaultValue != ""},
		Placeholder:  sql.NullString{String: req.Placeholder, Valid: req.Placeholder != ""},
		SortOrder:    int64(req.SortOrder),
	})
	if err != nil {
		log.Errorf("Failed to create custom field: %v", err)
		return nil, err
	}

	return &types.CustomFieldInfo{
		Id:           field.ID,
		ListId:       req.ListId,
		Name:         field.Name,
		FieldKey:     field.FieldKey,
		FieldType:    field.FieldType,
		Options:      req.Options,
		Required:     field.Required == 1,
		DefaultValue: field.DefaultValue.String,
		Placeholder:  field.Placeholder.String,
		SortOrder:    int(field.SortOrder),
		CreatedAt:    field.CreatedAt.String,
		UpdatedAt:    field.UpdatedAt.String,
	}, nil
}
