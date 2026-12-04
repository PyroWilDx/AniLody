package dependency

import (
	"anilody/internal/model"
	"context"
	"fmt"
	"github.com/machinebox/graphql"
	"slices"
)

var baseUrlAniList = "https://graphql.anilist.co"

func GetPublicAniList(userName string, userConfig model.UserConfig) []int {
	c := graphql.NewClient(baseUrlAniList)

	req := graphql.NewRequest(`
        query ($type: MediaType, $userName: String) {
            MediaListCollection(type: $type, userName: $userName) {
                lists {
                    entries {
                        status
                        score
                        media {
                            id
                        }
                    }
                }
            }
        }
    `)

	req.Var("type", "ANIME")
	req.Var("userName", userName)

	var userList model.AniListResponse
	err := c.Run(context.Background(), req, &userList)
	if err != nil {
		panic(fmt.Sprintf("Error Executing Query\n%v", err))
	}

	var userIds []int
	for _, list := range userList.MediaListCollection.Lists {
		for _, entry := range list.Entries {
			if entry.Score < userConfig.MinScore ||
				entry.Score > userConfig.MaxScore {
				continue
			}
			if !slices.Contains(userConfig.StatusList, entry.Status) {
				continue
			}
			userIds = append(userIds, entry.Media.Id)
		}
	}
	return userIds
}
