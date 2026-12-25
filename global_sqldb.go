package mysql_locks

import (
	"context"
	"fmt"
	"database/sql"
	mariadb_storage "github.com/storage-lock/go-mariadb-storage"
	mysql_storage "github.com/storage-lock/go-mysql-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

var sqlDbStorageLockFactoryBeanFactory *storage_lock_factory.StorageLockFactoryBeanFactory[*sql.DB, *sql.DB] = storage_lock_factory.NewStorageLockFactoryBeanFactory[*sql.DB, *sql.DB]()

// newMysqlStorage 指向 mysql_storage.NewMysqlStorage，包级变量以便单测注入构造失败，
// 覆盖 GetOrInit initFunc 的错误分支。
var newMysqlStorage = mysql_storage.NewMysqlStorage

func NewMariadbLockBySqlDb(ctx context.Context, db *sql.DB, lockId string) (*storage_lock.StorageLock, error) {
	factory, err := GetMariadbLockFactoryBySqlDb(ctx, db)
	if err != nil {
		return nil, err
	}
	return factory.CreateLock(lockId)
}

func NewMariadbLockBySqlDbWithOptions(ctx context.Context, db *sql.DB, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetMariadbLockFactoryBySqlDb(ctx, db)
	if err != nil {
		return nil, err
	}
	return factory.CreateLockWithOptions(options)
}

func GetMariadbLockFactoryBySqlDb(ctx context.Context, db *sql.DB) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	if db == nil {
		return nil, fmt.Errorf("db can not nil")
	}
	return sqlDbStorageLockFactoryBeanFactory.GetOrInit(ctx, db, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := mariadb_storage.NewMariadbConnectionManagerFromSqlDb(db)
		options := mysql_storage.NewMySQLStorageOptions().SetConnectionManager(connectionManager)
		if tp := currentTimeProvider(); tp != nil {
			options.SetTimeProvider(tp)
		}
		storage, err := newMysqlStorage(ctx, options)
		if err != nil {
			return nil, err
		}
		factory := storage_lock_factory.NewStorageLockFactory(storage, options.ConnectionManager)
		return factory, nil
	})
}
// GetMariadbLockFactoryBySqlDbWithStorageOptions 与 GetMariadbLockFactoryBySqlDb 相同，可额外指定底层 Storage 的可选参数。
//
// 注意：工厂按 *sql.DB 单例缓存，第一次初始化后这些参数不再生效；
// 想换时间源/表名请先 ShutdownAllFactories 再重建。
func GetMariadbLockFactoryBySqlDbWithStorageOptions(ctx context.Context, db *sql.DB, options *mysql_storage.MysqlStorageOptions) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	if options == nil {
		options = mysql_storage.NewMySQLStorageOptions()
	}
	return sqlDbStorageLockFactoryBeanFactory.GetOrInit(ctx, db, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := mariadb_storage.NewMariadbConnectionManagerFromSqlDb(db)
		options.SetConnectionManager(connectionManager)
		storage, err := mysql_storage.NewMysqlStorage(ctx, options)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*sql.DB](storage, connectionManager), nil
	})
}
