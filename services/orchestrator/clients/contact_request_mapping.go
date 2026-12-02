package clients

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
)

func fromProtoPreparedContactEmail(value *scientificmetadatav1.PreparedContactEmail) (domain.ContactRequestEmail, error) {
	if value == nil {
		return domain.ContactRequestEmail{}, fmt.Errorf("prepared contact email is nil")
	}

	if value.GetTargetEmail() == "" {
		return domain.ContactRequestEmail{}, fmt.Errorf("prepared contact email target is empty")
	}

	if value.GetSubject() == "" {
		return domain.ContactRequestEmail{}, fmt.Errorf("prepared contact email subject is empty")
	}

	if value.GetBody() == "" {
		return domain.ContactRequestEmail{}, fmt.Errorf("prepared contact email body is empty")
	}

	return domain.ContactRequestEmail{
		TargetEmail: value.GetTargetEmail(),
		Subject:     value.GetSubject(),
		Body:        value.GetBody(),
	}, nil
}
