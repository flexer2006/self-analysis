package main

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type GoroutineRepo struct{ MngColl *mongo.Collection }

func (r *GoroutineRepo) insertOne(
	ctx context.Context,
	g Goroutine,
) (*mongo.InsertOneResult, error) {
	return r.MngColl.InsertOne(ctx, g)
}

func (r *GoroutineRepo) findAll(
	ctx context.Context,
) ([]Goroutine, error) {
	return r.find(ctx, bson.D{})
}

func (r *GoroutineRepo) find(
	ctx context.Context,
	filter bson.D,
) ([]Goroutine, error) {
	cursor, errF := r.MngColl.Find(ctx, filter)
	if errF != nil {
		return nil, errF
	}
	defer func() {
		errC := cursor.Close(ctx)
		if errC != nil {
			log.Printf("no closd cursor: %e", errC)
		}
	}()

	var gs []Goroutine
	if errA := cursor.All(ctx, &gs); errA != nil {
		return nil, errA
	}

	return gs, nil
}

func (r *GoroutineRepo) upsertMany(
	ctx context.Context,
	gs []Goroutine,
) error {
	if len(gs) == 0 {
		return nil
	}

	models := make([]mongo.WriteModel, 0, len(gs))
	for _, g := range gs {
		update := bson.D{
			{Key: "$set", Value: bson.D{
				{Key: "function", Value: g.Function},
				{Key: "state", Value: g.State},
				{Key: "wait_reason", Value: g.WaitReason},
			}},
			{Key: "$setOnInsert", Value: bson.D{
				{Key: "created_at", Value: g.CreatedAt},
			}},
		}

		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.D{{Key: "_id", Value: g.ID}}).
			SetUpdate(update).
			SetUpsert(true),
		)
	}

	_, errB := r.MngColl.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false))
	return errB
}
