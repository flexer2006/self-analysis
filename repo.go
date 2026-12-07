package main

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type GoroutineRepo struct{ MngColl *mongo.Collection }

func (r *GoroutineRepo) insertOne(
	ctx context.Context,
	g Goroutine,
) (*mongo.InsertOneResult, error) {
	return r.MngColl.InsertOne(ctx, g)
}

func (r *GoroutineRepo) insertMany(
	ctx context.Context,
	gs []Goroutine,
) (*mongo.InsertManyResult, error) {
	return r.MngColl.InsertMany(ctx, gs)
}

func (r *GoroutineRepo) findOne(
	ctx context.Context,
	gID string,
) (Goroutine, error) {
	var g Goroutine

	err := r.MngColl.FindOne(ctx, bson.D{
		{Key: "_id", Value: gID},
	}).Decode(&g)
	if err != nil {
		return Goroutine{}, err
	}

	return g, nil
}

func (r *GoroutineRepo) findAll(
	ctx context.Context,
) ([]Goroutine, error) {
	return r.find(ctx, bson.D{})
}

func (r *GoroutineRepo) findByState(
	ctx context.Context,
	state string,
) ([]Goroutine, error) {
	return r.find(ctx, bson.D{
		{Key: "state", Value: state},
	})
}

func (r *GoroutineRepo) findByFunction(
	ctx context.Context,
	fn string,
) ([]Goroutine, error) {
	return r.find(ctx, bson.D{
		{Key: "function", Value: fn},
	})
}

func (r *GoroutineRepo) find(
	ctx context.Context,
	filter bson.D,
) ([]Goroutine, error) {
	cursor, err := r.MngColl.Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var gs []Goroutine
	if err := cursor.All(ctx, &gs); err != nil {
		return nil, err
	}

	return gs, nil
}

func (r *GoroutineRepo) updateOne(
	ctx context.Context,
	gID string,
	val Goroutine,
) (*mongo.UpdateResult, error) {
	update := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "function", Value: val.Function},
			{Key: "state", Value: val.State},
			{Key: "created_at", Value: val.CreatedAt},
			{Key: "wait_reason", Value: val.WaitReason},
		}},
	}

	return r.MngColl.UpdateByID(ctx, gID, update)
}

func (r *GoroutineRepo) updateState(
	ctx context.Context,
	gID string,
	state string,
) (*mongo.UpdateResult, error) {
	update := bson.D{
		{Key: "$set", Value: bson.D{
			{Key: "state", Value: state},
		}},
	}

	return r.MngColl.UpdateByID(ctx, gID, update)
}

func (r *GoroutineRepo) deleteOne(
	ctx context.Context,
	gID string,
) (int64, error) {
	res, err := r.MngColl.DeleteOne(ctx, bson.D{
		{Key: "_id", Value: gID},
	})
	if err != nil {
		return 0, err
	}

	return res.DeletedCount, nil
}

func (r *GoroutineRepo) deleteAll(
	ctx context.Context,
) (int64, error) {
	res, err := r.MngColl.DeleteMany(ctx, bson.D{})
	if err != nil {
		return 0, err
	}

	return res.DeletedCount, nil
}

func (r *GoroutineRepo) deleteByState(
	ctx context.Context,
	state string,
) (int64, error) {
	res, err := r.MngColl.DeleteMany(ctx, bson.D{
		{Key: "state", Value: state},
	})
	if err != nil {
		return 0, err
	}

	return res.DeletedCount, nil
}

func (r *GoroutineRepo) count(
	ctx context.Context,
) (int64, error) {
	return r.MngColl.CountDocuments(ctx, bson.D{})
}

func (r *GoroutineRepo) exists(
	ctx context.Context,
	gID string,
) (bool, error) {
	err := r.MngColl.FindOne(ctx, bson.D{
		{Key: "_id", Value: gID},
	}).Err()

	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func (r *GoroutineRepo) createCollection(
	ctx context.Context,
	name string,
) (*mongo.Collection, error) {
	db := r.MngColl.Database()

	if err := db.CreateCollection(ctx, name); err != nil {
		return nil, err
	}

	return db.Collection(name), nil
}

func (r *GoroutineRepo) dropCollection(
	ctx context.Context,
) error {
	return r.MngColl.Drop(ctx)
}

func (r *GoroutineRepo) listCollections(
	ctx context.Context,
) ([]string, error) {
	return r.MngColl.Database().ListCollectionNames(ctx, bson.D{})
}

func (r *GoroutineRepo) collectionCount(
	ctx context.Context,
) (int64, error) {
	return r.MngColl.EstimatedDocumentCount(ctx)
}
