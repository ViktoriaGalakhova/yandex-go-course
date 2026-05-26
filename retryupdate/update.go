package retryupdate

import (
	"errors"

	"github.com/gofrs/uuid"
	"gitlab.com/slon/shad-go/retryupdate/kvapi"
)

func UpdateValue(c kvapi.Client, key string, updateFn func(oldValue *string) (newValue string, err error)) error {
retry:
	for {
		getResp, err := c.Get(&kvapi.GetRequest{Key: key})
		switch {
		case err == nil:
			oldValue := getResp.Value
			newValue, err := updateFn(&oldValue)
			if err != nil {
				return err
			}
			newVersion := uuid.Must(uuid.NewV4())

		setLoop:
			for {
				_, err := c.Set(&kvapi.SetRequest{
					Key:        key,
					Value:      newValue,
					OldVersion: getResp.Version,
					NewVersion: newVersion,
				})

				switch {
				case err == nil:
					return nil

				default:
					var (
						authErr     *kvapi.AuthError
						conflictErr *kvapi.ConflictError
					)
					switch {
					case errors.As(err, &authErr):
						return err

					case errors.As(err, &conflictErr):
						if conflictErr.ExpectedVersion == newVersion {
							return nil
						}
						break setLoop
					case errors.Is(err, kvapi.ErrKeyNotFound):
						var buildErr error
						newValue, buildErr = updateFn(nil)
						if buildErr != nil {
							return buildErr
						}
						newVersion = uuid.Must(uuid.NewV4())

						_, err = c.Set(&kvapi.SetRequest{
							Key:        key,
							Value:      newValue,
							OldVersion: uuid.UUID{},
							NewVersion: newVersion,
						})
						switch {
						case err == nil:
							return nil
						default:
							var (
								auth2     *kvapi.AuthError
								conflict2 *kvapi.ConflictError
							)
							switch {
							case errors.As(err, &auth2):
								return err
							case errors.As(err, &conflict2):
								break setLoop
							default:
								continue setLoop
							}
						}
					default:
						continue setLoop
					}
				}
			}
			continue retry

		case errors.Is(err, kvapi.ErrKeyNotFound):
			newVal, err := updateFn(nil)
			if err != nil {
				return err
			}
			newVersion := uuid.Must(uuid.NewV4())

			for {
				_, err = c.Set(&kvapi.SetRequest{
					Key:        key,
					Value:      newVal,
					OldVersion: uuid.UUID{},
					NewVersion: newVersion,
				})
				if err == nil {
					return nil
				}

				var authErr *kvapi.AuthError
				if errors.As(err, &authErr) {
					return err
				}
				var conflictErr *kvapi.ConflictError
				if errors.As(err, &conflictErr) {

					continue retry
				}
				continue
			}

		default:
			var authErr *kvapi.AuthError
			if errors.As(err, &authErr) {
				return err
			}
			continue
		}
	}
}
