package job

import (
	"os"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func GithubCallback() {

}

func GithubUrlGen(rdb *redis.Client) string {
	state := uuid.New().String()
	installationUrl := os.Getenv("installation_url")
	return (installationUrl + "?state=" + state)
}
