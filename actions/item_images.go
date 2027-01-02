package actions

import (
	"context"
	"crypto/rand"
	"errors"

	tenancy "github.com/orhan17/laravel-tenancy-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/images"
	"app/models"
)

// ErrImageRefused means that the file of an image is damaged, or has too many pixels.
var ErrImageRefused = errors.New("the image can't be used")

// withImage stores the image, if there is one, then calls save with the names of its
// files. It deletes them again when save fails: nothing would refer to them.
func withImage(ctx context.Context, upload *web.Upload, save func(original, thumbnail *string) error) error {
	if upload == nil {
		return save(nil, nil)
	}
	original, thumbnail, err := storeImage(ctx, upload)
	if err != nil {
		return err
	}

	if err := save(&original, &thumbnail); err != nil {
		// Even for a request that was given up.
		return errors.Join(err, deleteImages(context.WithoutCancel(ctx), original, thumbnail))
	}

	return nil
}

// storeImage writes the image and its small copy on the disk of the current space,
// under names that can't be guessed nor used twice.
func storeImage(ctx context.Context, upload *web.Upload) (original, thumbnail string, err error) {
	disk, err := tenancy.Storage(ctx)
	if err != nil {
		return "", "", err
	}
	file, err := upload.Open()
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	small, extension, err := images.Thumbnail(ctx, file)
	if errors.Is(err, images.ErrUnreadable) || errors.Is(err, images.ErrTooManyPixels) {
		return "", "", ErrImageRefused
	}
	if err != nil {
		return "", "", err
	}

	name := rand.Text()
	thumbnail = name + "-small." + extension
	if err := disk.Put(ctx, models.ImagePath(thumbnail), small); err != nil {
		return "", "", err
	}
	original, err = upload.StoreAs(ctx, disk, models.ImagesDirectory, name+"."+models.ImageExtension(upload.ContentType()))
	if err != nil {
		return "", "", errors.Join(err, deleteImages(context.WithoutCancel(ctx), thumbnail))
	}

	return original[len(models.ImagePath("")):], thumbnail, nil
}

// deleteImagesWith deletes the files of the items of the query, once the transaction
// that deletes these items commits. It locks them all: one without an image could
// receive its first one meanwhile.
func deleteImagesWith(ctx context.Context, items *model.Builder[models.Item]) error {
	found, err := items.LockForUpdate().Select("image", "thumbnail").Get[models.Item](ctx)
	if err != nil {
		return err
	}

	var names []string
	for _, item := range found {
		names = append(names, item.ImageNames()...)
	}

	return deleteImagesAfterCommit(ctx, names)
}

// deleteImagesAfterCommit deletes the files once nothing refers to them anymore. A
// failure leaves files that no page shows: it's reported, and undoes nothing.
func deleteImagesAfterCommit(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return nil
	}

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		return deleteImages(context.WithoutCancel(ctx), names...)
	})
}

func deleteImages(ctx context.Context, names ...string) error {
	disk, err := tenancy.Storage(ctx)
	if err != nil {
		return err
	}
	paths := make([]string, len(names))
	for i, name := range names {
		paths[i] = models.ImagePath(name)
	}

	return disk.DeleteMany(ctx, paths)
}
