package filter

import (
	"groupiefilters/internal/models"
	"strconv"
	"strings"
)

func FilterArtists(artists []models.Artist, relations []models.Relation, minCreation, maxCreation, minAlbum, maxAlbum int, members []int, locations []string) []models.Artist {
	var result []models.Artist
	for _, artist := range artists {
		if artist.CreationDate < minCreation || artist.CreationDate > maxCreation {
			continue
		}
		albumYear, err := strconv.Atoi(strings.Split(artist.FirstAlbum, "-")[2])
		if err != nil {
			return nil
		}
		if albumYear < minAlbum || albumYear > maxAlbum {
			continue
		}
		result = append(result, artist)
	}
	return result
}
