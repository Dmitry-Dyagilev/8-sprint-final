package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавляем новую посылку в БД, проверяем отсутствие ошибки и наличии идентификатора
	number, err := store.Add(parcel)
	assert.NotEmpty(t, number)
	assert.NoError(t, err)

	// ОБНОВЛЯЕМ номер посылки, так как БД присвоила ID
	parcel.Number = number

	// get
	// получаем только что добавленную посылку, проверяем отсутствие ошибки
	p := Parcel{}
	p, err = store.Get(number)
	assert.NoError(t, err)

	// проверяем, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	assert.Equal(t, parcel, p)

	// delete
	// удаляем добавленную посылку, проверяем отсутствие ошибки
	// проверяем, что посылку больше нельзя получить из БД
	err = store.Delete(number)
	assert.NoError(t, err)
	_, err = store.Get(number)
	assert.Error(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавляем новую посылку в БД, проверяем отсутствие ошибки и наличии идентификатора
	number, err := store.Add(parcel)
	assert.NotEmpty(t, number)
	assert.NoError(t, err)

	// set address
	// обновляем адрес, проверяем отсутствие ошибки
	newAddress := "new test address"
	err = store.SetAddress(number, newAddress)
	assert.NoError(t, err)

	// check
	// получаем добавленную посылку и проверяем, что адрес обновился
	p := Parcel{}
	p, err = store.Get(number)
	assert.NoError(t, err)
	assert.Equal(t, newAddress, p.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавляем новую посылку в БД, проверяем отсутствие ошибки и наличии идентификатора
	number, err := store.Add(parcel)
	assert.NotEmpty(t, number)
	assert.NoError(t, err)

	// set status
	// обновляем статус, проверяем отсутствие ошибки
	status := ParcelStatusSent
	err = store.SetStatus(number, status)
	assert.NoError(t, err)

	// check
	// получаем добавленную посылку и проверяем, что статус обновился
	p := Parcel{}
	p, err = store.Get(number)
	assert.NoError(t, err)
	assert.Equal(t, status, p.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db") // настройте подключение к БД
	require.NoError(t, err)
	defer db.Close()

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	// добавляем новую посылку в БД, проверяем отсутствие ошибки и наличии идентификатора
	for i := 0; i < len(parcels); i++ {
		id, err := db.Exec("insert into parcel (client, status, address, created_at) values (:client, :status, :address, :created_at)",
			sql.Named("client", parcels[i].Client),
			sql.Named("status", parcels[i].Status),
			sql.Named("address", parcels[i].Address),
			sql.Named("created_at", parcels[i].CreatedAt))
		assert.NoError(t, err)

		lastID, err := id.LastInsertId()
		assert.NoError(t, err)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = int(lastID)

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[int(lastID)] = parcels[i]
	}

	// get by client
	// получем список посылок по идентификатору клиента, сохранённого в переменной client
	storedParcels, err := db.Query("select number, client, status, address, created_at from parcel where client = :client",
		sql.Named("client", client))
	// убедитесь в отсутствии ошибки
	assert.NoError(t, err)
	defer storedParcels.Close()

	// проверяем, что количество полученных посылок совпадает с количеством добавленных
	var res []Parcel
	for storedParcels.Next() {
		var p Parcel
		err = storedParcels.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		assert.NoError(t, err)
		res = append(res, p)
	}
	assert.Equal(t, len(parcelMap), len(res))

	// check
	for _, parcel := range res {
		// порверяем, что все посылки из storedParcels есть в parcelMap
		addedParcel, storedParcel := parcelMap[parcel.Number]
		assert.True(t, storedParcel, parcel.Number)

		// порверяем, что значения полей полученных посылок заполнены верно
		assert.Equal(t, addedParcel.Client, parcel.Client)
		assert.Equal(t, addedParcel.Status, parcel.Status)
		assert.Equal(t, addedParcel.Address, parcel.Address)
	}
}
