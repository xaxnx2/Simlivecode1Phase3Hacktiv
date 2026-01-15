package repository

import (
	"context"
	"fmt"
	model "simlivecode11/Model"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type GameRepository struct {
	Collection mongo.Collection
}

func NewGameRepo(Collection mongo.Collection) GameRepository {
	return GameRepository{Collection: Collection}
}

func (r *GameRepository) Get() ([]model.Game, error) {
	var games []model.Game

	result, err := r.Collection.Find(context.Background(), bson.M{})
	if err != nil {
		fmt.Println("error in repo", err)
		return nil, err
	}
	// for result.Next(context.TODO()) {
	// 	var game model.Game
	// 	err := result.Decode(&game)
	// 	if err != nil {
	// 		fmt.Println(err)
	// 		return games, err
	// 	}
	// 	games = append(games, game)
	// }
	err = result.All(context.Background(), &games)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	fmt.Println(games)
	return games, nil
}

func (r *GameRepository) GetById(g model.Game) (model.Game, error) {
	var game model.Game

	filter := bson.M{"_id": g.GameID}
	err := r.Collection.FindOne(context.TODO(), filter).Decode(&game)
	if err != nil {
		fmt.Println("error in repo", err)
		return game, err
	}
	return game, nil
}

func (r *GameRepository) Create(g model.Game) error {

	_, err := r.Collection.InsertOne(context.TODO(), g)
	if err != nil {
		fmt.Println("error in repo", err)
		return err
	}
	return nil
}

func (r *GameRepository) Update(g model.Game) error {

	filter := bson.M{"_id": g.GameID}
	update := bson.M{
		"$set": bson.M{
			"title":       g.Title,
			"description": g.Description,
			"releasedate": g.ReleaseDate,
			"version":     g.Version,
			"platform":    g.Platform,
			"updateddate": time.Now(),
			"gotoupdate":  g.GoToUpdate,
		},
	}
	_, err := r.Collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return err
	}
	return nil
}

func (r *GameRepository) Delete(g model.Game) error {
	filter := bson.M{"_id": g.GameID}

	_, err := r.Collection.DeleteOne(context.TODO(), filter)
	if err != nil {
		return err
	}
	return nil
}
