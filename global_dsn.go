package postgresql_locks

import (
	"context"
	"database/sql"
	postgresql_storage "github.com/storage-lock/go-postgresql-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

var (
	globalUriLockFactory = storage_lock_factory.NewStorageLockFactoryBeanFactory[string, *sql.DB]()
)

// NewLockByDSN 从DSN创建锁
func NewLockByDSN(ctx context.Context, dsn string, lockId string) (*storage_lock.StorageLock, error) {
	init, err := GetLockFactoryByDSN(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return init.CreateLock(lockId)
}

func NewLockByDSNWithOptions(ctx context.Context, dsn string, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	init, err := GetLockFactoryByDSN(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return init.CreateLockWithOptions(options)
}

func GetLockFactoryByDSN(ctx context.Context, dsn string) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	return globalUriLockFactory.GetOrInit(ctx, dsn, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := postgresql_storage.NewPostgresqlConnectionGetterFromDsn(dsn)
		options := postgresql_storage.NewPostgresqlStorageOptions().SetConnectionManager(connectionManager)
		if tp := currentTimeProvider(); tp != nil {
			options.SetTimeProvider(tp)
		}
		storage, err := postgresql_storage.NewPostgresqlStorage(ctx, options)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*sql.DB](storage, connectionManager), nil
	})
}

// GetLockFactoryByDSNWithStorageOptions 与 GetLockFactoryByDSN 相同，可额外指定底层 Storage 的可选参数。
//
// 注意：工厂按 dsn 单例缓存，第一次初始化后这些参数不再生效；
// 想换时间源/表名请先 ShutdownAllFactories 再重建。
func GetLockFactoryByDSNWithStorageOptions(ctx context.Context, dsn string, options *postgresql_storage.PostgresqlStorageOptions) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	if options == nil {
		options = postgresql_storage.NewPostgresqlStorageOptions()
	}
	return globalUriLockFactory.GetOrInit(ctx, dsn, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := postgresql_storage.NewPostgresqlConnectionGetterFromDsn(dsn)
		options.SetConnectionManager(connectionManager)
		storage, err := postgresql_storage.NewPostgresqlStorage(ctx, options)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*sql.DB](storage, connectionManager), nil
	})
}

