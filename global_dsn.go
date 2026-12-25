package mysql_locks

import (
	"context"
	"database/sql"
	mariadb_storage "github.com/storage-lock/go-mariadb-storage"
	mysql_storage "github.com/storage-lock/go-mysql-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

var dsnStorageLockFactoryBeanFactory *storage_lock_factory.StorageLockFactoryBeanFactory[string, *sql.DB] = storage_lock_factory.NewStorageLockFactoryBeanFactory[string, *sql.DB]()

func NewMariadbLockByDsn(ctx context.Context, dsn string, lockId string) (*storage_lock.StorageLock, error) {
	factory, err := GetMariadbLockFactoryByDsn(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return factory.CreateLock(lockId)
}

func NewMariadbLockByDsnWithOptions(ctx context.Context, uri string, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetMariadbLockFactoryByDsn(ctx, uri)
	if err != nil {
		return nil, err
	}
	return factory.CreateLockWithOptions(options)
}

func GetMariadbLockFactoryByDsn(ctx context.Context, dsn string) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	return dsnStorageLockFactoryBeanFactory.GetOrInit(ctx, dsn, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := mariadb_storage.NewMariadbConnectionManagerFromDsn(dsn)
		options := mysql_storage.NewMySQLStorageOptions().SetConnectionManager(connectionManager)
		if tp := currentTimeProvider(); tp != nil {
			options.SetTimeProvider(tp)
		}
		storage, err := mysql_storage.NewMysqlStorage(ctx, options)
		if err != nil {
			return nil, err
		}
		factory := storage_lock_factory.NewStorageLockFactory(storage, options.ConnectionManager)
		return factory, nil
	})
}

// GetMariadbLockFactoryByDsnWithStorageOptions 与 GetMariadbLockFactoryByDsn 相同，可额外指定底层 Storage 的可选参数。
//
// 注意：工厂按 dsn 单例缓存，第一次初始化后这些参数不再生效；
// 想换时间源/表名请先 ShutdownAllFactories 再重建。
func GetMariadbLockFactoryByDsnWithStorageOptions(ctx context.Context, dsn string, options *mysql_storage.MysqlStorageOptions) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	if options == nil {
		options = mysql_storage.NewMySQLStorageOptions()
	}
	return dsnStorageLockFactoryBeanFactory.GetOrInit(ctx, dsn, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := mariadb_storage.NewMariadbConnectionManagerFromDsn(dsn)
		options.SetConnectionManager(connectionManager)
		storage, err := mysql_storage.NewMysqlStorage(ctx, options)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*sql.DB](storage, connectionManager), nil
	})
}

