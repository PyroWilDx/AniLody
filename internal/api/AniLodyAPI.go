package api

import (
	"anilody/internal/dependency"
	"anilody/internal/model"
	"strings"
)

func GetAniLodies(userConfig model.UserConfig) []model.AniLody {
	var aniLodies []model.AniLody

	var userIds []int
	switch userConfig.UserSite {
	case "AniList":
		userIds = dependency.GetPublicAniList(userConfig.UserName, userConfig)
	}

	userAnimes, perPage := dependency.GetAnimeThemes(userIds, userConfig.UserSite, 0, 1)
	for i := 0; i < len(userIds); i += perPage {
		userAnimes, perPage = dependency.GetAnimeThemes(userIds, userConfig.UserSite, i, perPage)

		for _, anime := range userAnimes {
			for _, animeTheme := range anime.AnimeThemes {
				if (isOp(animeTheme.Slug) && !userConfig.IncOp) ||
					(isEd(animeTheme.Slug) && !userConfig.IncEd) {
					continue
				}

				for _, animeThemeEntry := range animeTheme.AnimeThemeEntries {
					if animeThemeEntry.Version >= 2 {
						break
					}

					for _, video := range animeThemeEntry.Videos {
						aniLodies = append(aniLodies, model.AniLody{
							ImageURL:   anime.Images[0].Link,
							AnimeTitle: anime.Name,
							Slug:       getSlug(animeTheme.Slug),
							SongTitle:  animeTheme.Song.Title,
							AudioURL:   video.Audio.Link,
						})

						break
					}
				}
			}
		}
	}

	return aniLodies
}

func isOp(aSlug string) bool {
	return aSlug[0] == 'O'
}

func isEd(aSlug string) bool {
	return aSlug[0] == 'E'
}

func getSlug(aSlug string) string {
	return string(aSlug[0]) + strings.ToLower(aSlug[1:])
}
