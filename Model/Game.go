package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// | Game |
// |-------------------------|
// | GameID INT          |
// | Title VARCHAR(255)      |
// | Description TEXT        |
// | ReleaseDate DATE        |
// | Version VARCHAR(20)    |
// | Platform VARCHAR(50)    |
// | UpdatedDate date    |
// | GoToUpdate int (1/0)    |

type Game struct {
	GameID      primitive.ObjectID `bson:"_id,omitempty" json:"gameid"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description" json:"description"`
	ReleaseDate string             `bson:"releasedate" json:"releasedate"`
	Version     string             `bson:"version" json:"version"`
	Platform    string             `bson:"platform" json:"platform"`
	UpdatedDate time.Time          `bson:"updateddate" json:"updateddate"`
	GoToUpdate  int                `bson:"gotoupdate" json:"gotoupdate"`
}
