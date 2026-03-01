package httptransport

import (
	"strconv"
	"strings"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
)

// Legacy helper functions kept in server package for compatibility tests.
func parseUint32Param(v string) (uint32, error) {
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(n), nil
}

func applyGetUserQueryBy(req *identityV1.GetUserRequest, rawID, rawUsername string) error {
	if req == nil {
		return nil
	}
	if rawID = strings.TrimSpace(rawID); rawID != "" {
		id, err := parseUint32Param(rawID)
		if err != nil {
			return err
		}
		req.QueryBy = &identityV1.GetUserRequest_Id{Id: id}
		return nil
	}
	if rawUsername = strings.TrimSpace(rawUsername); rawUsername != "" {
		req.QueryBy = &identityV1.GetUserRequest_Username{Username: rawUsername}
	}
	return nil
}

func applyDeleteUserDeleteBy(req *identityV1.DeleteUserRequest, rawID, rawUsername string) error {
	if req == nil {
		return nil
	}
	if rawID = strings.TrimSpace(rawID); rawID != "" {
		id, err := parseUint32Param(rawID)
		if err != nil {
			return err
		}
		req.DeleteBy = &identityV1.DeleteUserRequest_Id{Id: id}
		return nil
	}
	if rawUsername = strings.TrimSpace(rawUsername); rawUsername != "" {
		req.DeleteBy = &identityV1.DeleteUserRequest_Username{Username: rawUsername}
	}
	return nil
}

func applyUserExistsQueryBy(req *identityV1.UserExistsRequest, rawID, rawUsername string) error {
	if req == nil {
		return nil
	}
	if rawID = strings.TrimSpace(rawID); rawID != "" {
		id, err := parseUint32Param(rawID)
		if err != nil {
			return err
		}
		req.QueryBy = &identityV1.UserExistsRequest_Id{Id: id}
		return nil
	}
	if rawUsername = strings.TrimSpace(rawUsername); rawUsername != "" {
		req.QueryBy = &identityV1.UserExistsRequest_Username{Username: rawUsername}
	}
	return nil
}
