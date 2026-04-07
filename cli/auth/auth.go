package auth

import (
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

func Auth() (*azidentity.AzureCLICredential, error) {
	cred, err := azidentity.NewAzureCLICredential(nil)
	if err != nil {
		return nil, err
	}

	return cred, nil
}
