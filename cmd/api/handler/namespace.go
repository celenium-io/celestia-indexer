// SPDX-FileCopyrightText: 2025 Bb Strategy Pte. Ltd. <celenium@baking-bad.org>
// SPDX-License-Identifier: MIT

package handler

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/celestiaorg/celestia-app/v11/pkg/appconsts"
	"github.com/celestiaorg/celestia-app/v11/pkg/da"
	fibretypes "github.com/celestiaorg/celestia-app/v11/x/fibre/types"
	"github.com/celestiaorg/go-square/v4/share"

	"github.com/celenium-io/celestia-indexer/pkg/types"
	"github.com/celestiaorg/go-square/v4"

	"github.com/celenium-io/celestia-indexer/cmd/api/handler/responses"
	"github.com/celenium-io/celestia-indexer/internal/storage"
	testsuite "github.com/celenium-io/celestia-indexer/internal/test_suite"
	"github.com/celenium-io/celestia-indexer/pkg/node"
	nodeTypes "github.com/celenium-io/celestia-indexer/pkg/node/types"
	"github.com/celestiaorg/celestia-app/v11/pkg/proof"
	"github.com/labstack/echo/v4"
	"github.com/pkg/errors"
)

type NamespaceHandler struct {
	namespace   storage.INamespace
	blobLogs    storage.IBlobLog
	rollups     storage.IRollup
	address     storage.IAddress
	blob        node.DalApi
	state       storage.IState
	node        node.Api
	indexerName string
}

func NewNamespaceHandler(
	namespace storage.INamespace,
	blobLogs storage.IBlobLog,
	rollups storage.IRollup,
	address storage.IAddress,
	state storage.IState,
	indexerName string,
	blob node.DalApi,
	node node.Api,
) *NamespaceHandler {
	return &NamespaceHandler{
		namespace:   namespace,
		blobLogs:    blobLogs,
		rollups:     rollups,
		address:     address,
		blob:        blob,
		state:       state,
		indexerName: indexerName,
		node:        node,
	}
}

type getNamespaceRequest struct {
	Id string `param:"id" validate:"required,hexadecimal,len=56"`
}

// Get godoc
//
//	@Summary		Get namespace info
//	@Description	Returns all versions of the namespace identified by the given 28-byte hex namespace id. Each namespace version is returned as a separate entry.
//	@Tags			namespace
//	@ID				get-namespace
//	@Param			id	path	string	true	"Namespace id in hexadecimal"	minlength(56)	maxlength(56)	example(4723ce10b187716adfc55ff7e6d9179c226e6b5440b02577cca49d02)
//	@Produce		json
//	@Success		200	{array}		responses.Namespace
//	@Failure		400	{object}	Error
//	@Failure		500	{object}	Error
//	@Router			/namespace/{id} [get]
func (handler *NamespaceHandler) Get(c echo.Context) error {
	req, err := bindAndValidate[getNamespaceRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}

	namespaceId, err := hex.DecodeString(req.Id)
	if err != nil {
		return badRequestError(c, err)
	}

	namespace, err := handler.namespace.ByNamespaceId(c.Request().Context(), namespaceId)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	response := make([]responses.Namespace, len(namespace))
	for i := range namespace {
		response[i] = responses.NewNamespace(namespace[i])
	}

	return returnArray(c, response)
}

type getNamespaceByHashRequest struct {
	Hash string `param:"hash" validate:"required,base64,namespace"`
}

// GetByHash godoc
//
//	@Summary		Get namespace info by base64
//	@Description	Returns namespace details for the given base64-encoded namespace identity (version byte + namespace id). Returns 204 if the namespace is not found.
//	@Tags			namespace
//	@ID				get-namespace-base64
//	@Param			hash	path	string	true	"Base64-encoded namespace id and version"	example(AAAAAAAAAAAAAAAAAAAAAAAAAAAAs2bWWU6FOB0=)
//	@Produce		json
//	@Success		200	{object}	responses.Namespace
//	@Success		204
//	@Failure		400	{object}	Error
//	@Failure		500	{object}	Error
//	@Router			/namespace_by_hash/{hash} [get]
func (handler *NamespaceHandler) GetByHash(c echo.Context) error {
	req, err := bindAndValidate[getNamespaceByHashRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}

	hash, err := base64.StdEncoding.DecodeString(req.Hash)
	if err != nil {
		return badRequestError(c, err)
	}

	version := hash[0]
	namespaceId := hash[1:]

	namespace, err := handler.namespace.ByNamespaceIdAndVersion(c.Request().Context(), namespaceId, version)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}
	return c.JSON(http.StatusOK, responses.NewNamespace(namespace))
}

type getNamespaceWithVersionRequest struct {
	Id      string `param:"id"      validate:"required,hexadecimal,len=56"`
	Version byte   `param:"version"`
}

// GetWithVersion godoc
//
//	@Summary		Get namespace info by id and version
//	@Description	Returns namespace details for the specific combination of namespace id (28 hex bytes) and version byte. Returns 204 if the namespace is not found.
//	@Tags			namespace
//	@ID				get-namespace-by-version-and-id
//	@Param			id		path	string	true	"Namespace id in hexadecimal"	minlength(56)	maxlength(56)	example(4723ce10b187716adfc55ff7e6d9179c226e6b5440b02577cca49d02)
//	@Param			version	path	integer	true	"Version of namespace"	example(1)
//	@Produce		json
//	@Success		200	{object}	responses.Namespace
//	@Success		204
//	@Failure		400	{object}	Error
//	@Failure		500	{object}	Error
//	@Router			/namespace/{id}/{version} [get]
func (handler *NamespaceHandler) GetWithVersion(c echo.Context) error {
	req, err := bindAndValidate[getNamespaceWithVersionRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}

	namespaceId, err := hex.DecodeString(req.Id)
	if err != nil {
		return badRequestError(c, err)
	}

	namespace, err := handler.namespace.ByNamespaceIdAndVersion(c.Request().Context(), namespaceId, req.Version)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	return c.JSON(http.StatusOK, responses.NewNamespace(namespace))
}

type namespaceList struct {
	Limit  int64  `query:"limit"   validate:"omitempty,min=1,max=100"`
	Offset int64  `query:"offset"  validate:"omitempty,min=0"`
	Sort   string `query:"sort"    validate:"omitempty,oneof=asc desc"`
	SortBy string `query:"sort_by" validate:"omitempty,oneof=time pfb_count pff_count size"`
}

func (p *namespaceList) SetDefault() {
	if p.Limit == 0 {
		p.Limit = 10
	}
	if p.Sort == "" {
		p.Sort = desc
	}
}

// List godoc
//
//	@Summary		List namespace info
//	@Description	Returns a paginated list of namespaces. Supports sorting by creation time, PayForBlobs count, or total blob size.
//	@Tags			namespace
//	@ID				list-namespace
//	@Param			limit	query	integer	false	"Count of requested entities"					minimum(1)	maximum(100)	example(10)
//	@Param			offset	query	integer	false	"Offset"										minimum(0)	example(10)
//	@Param			sort	query	string	false	"Sort order. Default: desc"						Enums(asc, desc)	example(asc)
//	@Param			sort_by	query	string	false	"Sort field. If it's empty internal id is used"	Enums(time, pfb_count, pff_count, size)	example(time)
//	@Produce		json
//	@Success		200	{array}		responses.Namespace
//	@Failure		400	{object}	Error
//	@Failure		500	{object}	Error
//	@Router			/namespace [get]
func (handler *NamespaceHandler) List(c echo.Context) error {
	req, err := bindAndValidate[namespaceList](c)
	if err != nil {
		return badRequestError(c, err)
	}
	req.SetDefault()

	namespace, err := handler.namespace.ListWithSort(c.Request().Context(), req.SortBy, pgSort(req.Sort), req.Limit, req.Offset)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}
	response := make([]responses.Namespace, len(namespace))
	for i := range namespace {
		response[i] = responses.NewNamespace(namespace[i])
	}
	return returnArray(c, response)
}

type getBlobsRequest struct {
	Hash   string      `param:"hash"   validate:"required,base64"`
	Height types.Level `param:"height" validate:"required,min=1"`
}

// GetBlobs godoc
//
//	@Summary		Get namespace blobs on height
//	@Description	Returns all blobs submitted to the given namespace (identified by base64-encoded hash) at the specified block height, fetched directly from the DA node.
//	@Tags			namespace
//	@ID				get-namespace-blobs
//	@Param			hash	path	string	true	"Base64-encoded namespace id and version"	example(AAAAAAAAAAAAAAAAAAAAAAAAAAAAs2bWWU6FOB0=)
//	@Param			height	path	integer	true	"Block height"	minimum(1)	example(123)	format(int64)
//	@Produce		json
//	@Success		200	{array}		responses.Blob
//	@Failure		400	{object}	Error
//	@Router			/namespace_by_hash/{hash}/{height} [get]
func (handler *NamespaceHandler) GetBlobs(c echo.Context) error {
	req, err := bindAndValidate[getBlobsRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}

	blobs, err := handler.blob.Blobs(c.Request().Context(), req.Height, req.Hash)
	if err != nil {
		return badRequestError(c, err)
	}

	return c.JSON(http.StatusOK, blobs)
}

type listByNamespace struct {
	Id      string `param:"id"      validate:"required,hexadecimal,len=56"`
	Version byte   `param:"version"`
	Limit   int64  `query:"limit"   validate:"omitempty,min=1,max=100"`
	Offset  int64  `query:"offset"  validate:"omitempty,min=0"`
}

func (req *listByNamespace) SetDefault() {
	if req.Limit == 0 {
		req.Limit = 10
	}
}

// GetMessages godoc
//
//	@Summary		Get namespace messages by id and version
//	@Description	Returns a paginated list of Cosmos SDK messages (e.g. MsgPayForBlobs) that referenced this namespace, identified by version byte and namespace id.
//	@Tags			namespace
//	@ID				get-namespace-messages
//	@Param			id		path	string	true	"Namespace id in hexadecimal"	minlength(56)	maxlength(56)	example(4723ce10b187716adfc55ff7e6d9179c226e6b5440b02577cca49d02)
//	@Param			version	path	integer	true	"Version of namespace"	example(1)
//	@Param			limit	query	integer	false	"Count of requested entities"	minimum(1)	maximum(100)	example(10)
//	@Param			offset	query	integer	false	"Offset"						minimum(0)	example(10)
//	@Produce		json
//	@Success		200	{array}	responses.NamespaceMessage
//	@Success		204
//	@Failure		400	{object}	Error
//	@Failure		500	{object}	Error
//	@Router			/namespace/{id}/{version}/messages [get]
func (handler *NamespaceHandler) GetMessages(c echo.Context) error {
	req, err := bindAndValidate[listByNamespace](c)
	if err != nil {
		return badRequestError(c, err)
	}
	req.SetDefault()

	namespaceId, err := hex.DecodeString(req.Id)
	if err != nil {
		return badRequestError(c, err)
	}

	ns, err := handler.namespace.ByNamespaceIdAndVersion(c.Request().Context(), namespaceId, req.Version)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	messages, err := handler.namespace.Messages(c.Request().Context(), ns.Id, req.Limit, req.Offset)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	response := make([]responses.NamespaceMessage, len(messages))
	for i := range response {
		msg, err := responses.NewNamespaceMessage(messages[i])
		if err != nil {
			return handleError(c, err, handler.namespace)
		}
		response[i] = msg
	}

	return returnArray(c, response)
}

type listBlobsRequest struct {
	Limit      int64       `query:"limit"      validate:"omitempty,min=1,max=100"`
	Offset     int64       `query:"offset"     validate:"omitempty,min=0"`
	Sort       string      `query:"sort"       validate:"omitempty,oneof=asc desc"`
	SortBy     string      `query:"sort_by"    validate:"omitempty,oneof=time size"`
	Commitment string      `query:"commitment" validate:"omitempty,base64url"`
	Signers    StringArray `query:"signers"    validate:"omitempty,dive,address"`
	Namespaces StringArray `query:"namespaces" validate:"omitempty,dive,namespace"`
	Cursor     uint64      `query:"cursor"     validate:"omitempty,min=0"`
	Source     string      `query:"source"     validate:"omitempty,blob_source"`

	From int64 `example:"1692892095" query:"from" swaggertype:"integer" validate:"omitempty,min=1,max=16725214800"`
	To   int64 `example:"1692892095" query:"to"   swaggertype:"integer" validate:"omitempty,min=1,max=16725214800"`
}

func (req *listBlobsRequest) SetDefault() {
	if req.Limit == 0 {
		req.Limit = 0
	}
	if req.Sort == "" {
		req.Sort = desc
	}
}

func (req listBlobsRequest) toDbRequest(ctx context.Context, ns storage.INamespace, addrs storage.IAddress) (storage.ListBlobLogFilters, error) {
	fltrs := storage.ListBlobLogFilters{
		Limit:      req.Limit,
		Offset:     req.Offset,
		Sort:       pgSort(req.Sort),
		SortBy:     req.SortBy,
		Commitment: req.Commitment,
		Cursor:     req.Cursor,
		Namespaces: make([]uint64, len(req.Namespaces)),
		Source:     req.Source,
	}
	if req.From > 0 {
		fltrs.From = time.Unix(req.From, 0).UTC()
	}
	if req.To > 0 {
		fltrs.To = time.Unix(req.To, 0).UTC()
	}

	var err error

	if len(req.Namespaces) > 0 {
		for i := range req.Namespaces {
			hash, err := base64.StdEncoding.DecodeString(req.Namespaces[i])
			if err != nil {
				return fltrs, err
			}

			n, err := ns.ByNamespaceIdAndVersion(ctx, hash[1:], hash[0])
			if err != nil {
				return fltrs, err
			}
			fltrs.Namespaces[i] = n.Id
		}
	}

	if len(req.Signers) > 0 {
		hash := make([][]byte, len(req.Signers))
		for i := range req.Signers {
			if _, hash[i], err = types.Address(req.Signers[i]).Decode(); err != nil {
				return fltrs, err
			}
		}

		if fltrs.Signers, err = addrs.IdByHash(ctx, hash...); err != nil {
			return fltrs, err
		}
	}

	return fltrs, nil
}

// Blobs godoc
//
//	@Summary		List all blobs with filters
//	@Description	Returns a paginated list of blob log entries across all namespaces. Supports filtering by commitment, time range, signer addresses, and namespace identifiers. Cursor-based pagination is available via the cursor parameter.
//	@Tags			namespace
//	@ID				get-blobs
//	@Param			limit		query	integer	false	"Count of requested entities"					minimum(1)	maximum(100)	example(10)
//	@Param			offset		query	integer	false	"Offset"										minimum(0)	example(10)
//	@Param			sort		query	string	false	"Sort order. Default: desc"						Enums(asc, desc)	example(asc)
//	@Param			sort_by		query	string	false	"Sort field. If it's empty internal id is used"	Enums(time, size)	example(time)
//	@Param			commitment	query	string	false	"Commitment value in URLbase64 format"	example(vbGakK59-Non81TE3ULg5Ve5ufT9SFm_bCyY-WLR3gg=)
//	@Param			from		query	integer	false	"Time from in unix timestamp"	minimum(1)	example(1690000000)	format(int64)
//	@Param			to			query	integer	false	"Time to in unix timestamp"		minimum(1)	example(1720000000)	format(int64)
//	@Param			signers		query	[]string	false	"Comma-separated celestia addresses"	example(celestia1jc92qdnty48pafummfr8ava2tjtuhfdw774w60)	collectionFormat(csv)
//	@Param			namespaces	query	[]string	false	"Comma-separated celestia namespaces"	example(AAAAAAAAAAAAAAAAAAAAAAAAAAAAs2bWWU6FOB0=)	collectionFormat(csv)
//	@Param			cursor		query	integer	false	"Last entity id which is used for cursor pagination"	minimum(0)	example(100)	format(int64)
//	@Param			source	query	string	false	"Blob source. If it's empty both sources are returned"	Enums(pfb, fibre)	example(fibre)
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		responses.LightBlobLog
//	@Failure		400	{object}	Error
//	@Router			/blob [get]
func (handler *NamespaceHandler) Blobs(c echo.Context) error {
	req, err := bindAndValidate[listBlobsRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}
	req.SetDefault()

	fltrs, err := req.toDbRequest(c.Request().Context(), handler.namespace, handler.address)
	if err != nil {
		return handleError(c, err, handler.blobLogs)
	}

	blob, err := handler.blobLogs.ListBlobs(c.Request().Context(), fltrs)
	if err != nil {
		return badRequestError(c, err)
	}

	response := make([]responses.LightBlobLog, len(blob))
	for i := range blob {
		response[i] = responses.NewLightBlobLog(blob[i])
	}

	return returnArray(c, response)
}

type postBlobRequest struct {
	Hash       string      `example:"AAAAAAAAAAAAAAAAAAAAAAAAAAAAs2bWWU6FOB0="     json:"hash"       validate:"required,namespace"`
	Height     types.Level `example:"123456"                                       json:"height"     validate:"required,min=1"`
	Commitment string      `example:"vbGakK59+Non81TE3ULg5Ve5ufT9SFm/bCyY+WLR3gg=" json:"commitment" validate:"required,base64"`
}

// Blob godoc
//
//	@Summary					Get namespace blob by commitment on height
//	@Description				Returns the raw blob data from the Celestia DA layer for the given block height, namespace hash, and commitment. Requires API key authorization.
//	@Tags						namespace
//	@ID							get-blob
//	@Param						request	body postBlobRequest	true "Request body containing height, commitment and namespace hash"
//	@Accept						json
//	@Produce					json
//	@Success					200	{object}	responses.Blob
//	@Failure					400	{object}	Error
//	@Router						/blob [post]
//
//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						apikey
//	@description				To authorize your requests you have to select the required tariff on our site. Then you receive api key to authorize. Api key should be passed via request header `apikey`.
func (handler *NamespaceHandler) Blob(c echo.Context) error {
	req, err := bindAndValidate[postBlobRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}

	blob, err := handler.blob.Blob(c.Request().Context(), req.Height, req.Hash, req.Commitment)
	if err != nil {
		if errors.Is(err, nodeTypes.ErrBlobNotFound) {
			return c.NoContent(http.StatusNoContent)
		}
		return handleError(c, err, handler.blobLogs)
	}

	response, err := responses.NewBlob(blob)
	if err != nil {
		return handleError(c, err, handler.blobLogs)
	}

	return c.JSON(http.StatusOK, response)
}

// BlobMetadata godoc
//
//	@Summary		Get blob metadata by commitment on height
//	@Description	Returns indexed metadata for a blob (namespace, size, signer, share version, etc.) identified by block height, namespace hash, and commitment. Does not return raw blob data.
//	@Tags			namespace
//	@ID				get-blob-metadata
//	@Param			request	body postBlobRequest	true "Request body containing height, commitment and namespace hash"
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	responses.BlobLog
//	@Failure		400	{object}	Error
//	@Router			/blob/metadata [post]
//
//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							header
//	@name						apikey
//	@description				To authorize your requests you have to select the required tariff on our site. Then you receive api key to authorize. Api key should be passed via request header `apikey`.
func (handler *NamespaceHandler) BlobMetadata(c echo.Context) error {
	req, err := bindAndValidate[postBlobRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}
	namespaceId, err := base64.StdEncoding.DecodeString(req.Hash)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	ns, err := handler.namespace.ByNamespaceIdAndVersion(c.Request().Context(), namespaceId[1:], namespaceId[0])
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	blobMetadata, err := handler.blobLogs.Blob(c.Request().Context(), req.Height, ns.Id, req.Commitment)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	return c.JSON(http.StatusOK, responses.NewBlobLog(blobMetadata))
}

type getBlobLogsForNamespace struct {
	Id         string      `param:"id"         validate:"required,hexadecimal,len=56"`
	Version    byte        `param:"version"`
	Limit      int64       `query:"limit"      validate:"omitempty,min=1,max=100"`
	Offset     int64       `query:"offset"     validate:"omitempty,min=0"`
	Sort       string      `query:"sort"       validate:"omitempty,oneof=asc desc"`
	SortBy     string      `query:"sort_by"    validate:"omitempty,oneof=time size"`
	Commitment string      `query:"commitment" validate:"omitempty,base64url"`
	Joins      *bool       `query:"joins"      validate:"omitempty"`
	Signers    StringArray `query:"signers"    validate:"omitempty,dive,address"`
	Cursor     uint64      `query:"cursor"     validate:"omitempty,min=0"`
	Source     string      `query:"source"     validate:"omitempty,blob_source"`

	From int64 `example:"1692892095" query:"from" swaggertype:"integer" validate:"omitempty,min=1,max=16725214800"`
	To   int64 `example:"1692892095" query:"to"   swaggertype:"integer" validate:"omitempty,min=1,max=16725214800"`
}

func (req getBlobLogsForNamespace) getCommitment() (string, error) {
	if req.Commitment == "" {
		return "", nil
	}
	data, err := base64.URLEncoding.DecodeString(req.Commitment)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func (req *getBlobLogsForNamespace) SetDefault() {
	if req.Limit == 0 {
		req.Limit = 10
	}
	if req.Sort == "" {
		req.Sort = desc
	}
	if req.Joins == nil {
		req.Joins = testsuite.Ptr(true)
	}
}

// GetBlobLogs godoc
//
//	@Summary		Get blob changes for namespace
//	@Description	Returns a paginated list of blob log entries for the specified namespace version. Supports filtering by commitment, time range, signer addresses, and cursor-based pagination.
//	@Tags			namespace
//	@ID				get-blob-logs
//	@Param			id			path	string	true	"Namespace id in hexadecimal"	minlength(56)	maxlength(56)	example(4723ce10b187716adfc55ff7e6d9179c226e6b5440b02577cca49d02)
//	@Param			version		path	integer	true	"Version of namespace"	example(1)
//	@Param			limit		query	integer	false	"Count of requested entities"					minimum(1)	maximum(100)	example(10)
//	@Param			offset		query	integer	false	"Offset"										minimum(0)	example(10)
//	@Param			sort		query	string	false	"Sort order. Default: desc"						Enums(asc, desc)	example(asc)
//	@Param			sort_by		query	string	false	"Sort field. If it's empty internal id is used"	Enums(time, size)	example(time)
//	@Param			commitment	query	string	false	"Commitment value in URLbase64 format"	example(vbGakK59-Non81TE3ULg5Ve5ufT9SFm_bCyY-WLR3gg=)
//	@Param			from		query	integer	false	"Time from in unix timestamp"	minimum(1)	example(1690000000)	format(int64)
//	@Param			to			query	integer	false	"Time to in unix timestamp"		minimum(1)	example(1720000000)	format(int64)
//	@Param			joins		query	boolean	false	"Flag indicating whether entities of rollup, transaction and signer should be attached or not. Default: true"	example(true)
//	@Param			signers		query	[]string	false	"Comma-separated celestia addresses"	example(celestia1jc92qdnty48pafummfr8ava2tjtuhfdw774w60)	collectionFormat(csv)
//	@Param			cursor		query	integer	false	"Last entity id which is used for cursor pagination"	minimum(0)	example(100)	format(int64)
//	@Param			source	query	string	false	"Blob source. If it's empty both sources are returned"	Enums(pfb, fibre)	example(fibre)
//	@Produce		json
//	@Success		200	{array}		responses.BlobLog
//	@Failure		400	{object}	Error
//	@Failure		500	{object}	Error
//	@Router			/namespace/{id}/{version}/blobs [get]
func (handler *NamespaceHandler) GetBlobLogs(c echo.Context) error {
	req, err := bindAndValidate[getBlobLogsForNamespace](c)
	if err != nil {
		return badRequestError(c, err)
	}
	req.SetDefault()

	cm, err := req.getCommitment()
	if err != nil {
		return badRequestError(c, err)
	}

	namespaceId, err := hex.DecodeString(req.Id)
	if err != nil {
		return badRequestError(c, err)
	}

	ns, err := handler.namespace.ByNamespaceIdAndVersion(c.Request().Context(), namespaceId, req.Version)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	var ids []uint64
	if len(req.Signers) > 0 {
		hash := make([][]byte, len(req.Signers))
		for i := range req.Signers {
			_, h, err := types.Address(req.Signers[i]).Decode()
			if err != nil {
				return badRequestError(c, err)
			}
			hash[i] = h
		}
		ids, err = handler.address.IdByHash(c.Request().Context(), hash...)
		if err != nil {
			return handleError(c, err, handler.namespace)
		}
	}

	fltrs := storage.BlobLogFilters{
		Limit:      req.Limit,
		Offset:     req.Offset,
		Sort:       pgSort(req.Sort),
		SortBy:     req.SortBy,
		Commitment: cm,
		Joins:      *req.Joins,
		Signers:    ids,
		Cursor:     req.Cursor,
		To:         ns.LastMessageTime.Add(time.Second),
		Source:     req.Source,
	}

	if req.From > 0 {
		fltrs.From = time.Unix(req.From, 0).UTC()
	}
	if req.To > 0 {
		fltrs.To = time.Unix(req.To, 0).UTC()
	}

	logs, err := handler.blobLogs.ByNamespace(
		c.Request().Context(),
		ns.Id,
		fltrs,
	)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	response := make([]responses.BlobLog, len(logs))
	for i := range response {
		response[i] = responses.NewBlobLog(logs[i])
	}

	return returnArray(c, response)
}

// Rollups godoc
//
//	@Summary		List rollups using the namespace
//	@Description	Returns a paginated list of rollups that have submitted blobs to the given namespace (identified by hex id and version).
//	@Tags			namespace
//	@ID				get-namespace-rollups
//	@Param			id		path	string	true	"Namespace id in hexadecimal"	minlength(56)	maxlength(56)	example(4723ce10b187716adfc55ff7e6d9179c226e6b5440b02577cca49d02)
//	@Param			version	path	integer	true	"Version of namespace"	example(1)
//	@Param			limit	query	integer	false	"Count of requested entities"	minimum(1)	maximum(100)	example(10)
//	@Param			offset	query	integer	false	"Offset"						minimum(0)	example(10)
//	@Produce		json
//	@Success		200	{array}		responses.Rollup
//	@Failure		400	{object}	Error
//	@Failure		500	{object}	Error
//	@Router			/namespace/{id}/{version}/rollups [get]
func (handler *NamespaceHandler) Rollups(c echo.Context) error {
	req, err := bindAndValidate[listByNamespace](c)
	if err != nil {
		return badRequestError(c, err)
	}
	req.SetDefault()

	namespaceId, err := hex.DecodeString(req.Id)
	if err != nil {
		return badRequestError(c, err)
	}

	ns, err := handler.namespace.ByNamespaceIdAndVersion(c.Request().Context(), namespaceId, req.Version)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	rollups, err := handler.rollups.RollupsByNamespace(
		c.Request().Context(),
		ns.Id,
		req.Limit,
		req.Offset,
	)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	response := make([]responses.Rollup, len(rollups))
	for i := range response {
		response[i] = responses.NewRollup(&rollups[i])
	}

	return returnArray(c, response)
}

// BlobProofs godoc
//
//	@Summary		Get blob inclusion proofs
//	@Description	Returns NMT inclusion proofs for a blob identified by block height, namespace hash, and commitment. Proofs can be used to verify that the blob is included in the block's data square.
//	@Tags			namespace
//	@ID				get-blob-proof
//	@Param			request	body postBlobRequest	true "Request body containing height, commitment and namespace hash"
//	@Accept			json
//	@Produce		json
//	@Success		200	{array}		responses.BlobProof
//	@Failure		400	{object}	Error
//	@Router			/blob/proofs [post]
func (handler *NamespaceHandler) BlobProofs(c echo.Context) error {
	req, err := bindAndValidate[postBlobRequest](c)
	if err != nil {
		return badRequestError(c, err)
	}

	block, err := handler.node.Block(c.Request().Context(), req.Height)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	txs, err := fibretypes.ClassifyTxs(block.Block.Txs)
	if err != nil {
		return internalServerError(c, err)
	}
	dataSquare, err := square.Construct(
		txs,
		appconsts.SquareSizeUpperBound,
		appconsts.SubtreeRootThreshold,
	)

	if err != nil {
		return internalServerError(c, err)
	}

	startBlobIndex, endBlobIndex, err := responses.GetBlobShareIndexes(dataSquare, req.Hash, req.Commitment)
	if err != nil {
		return internalServerError(c, err)
	}
	blobSharesRange := share.Range{
		Start: startBlobIndex,
		End:   endBlobIndex,
	}

	eds, err := da.ExtendShares(share.ToBytes(dataSquare))
	if err != nil {
		return internalServerError(c, err)
	}

	namespaceBytes, err := base64.StdEncoding.DecodeString(req.Hash)
	if err != nil {
		return internalServerError(c, err)
	}

	namespace, err := share.NewNamespaceFromBytes(namespaceBytes)
	if err != nil {
		return internalServerError(c, err)
	}

	proofs, err := proof.NewShareInclusionProofFromEDS(eds, namespace, blobSharesRange)
	if err != nil {
		return handleError(c, err, handler.namespace)
	}

	return c.JSON(http.StatusOK, responses.NewProofs(proofs.ShareProofs))
}
