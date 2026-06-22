package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	res, err := s.db.Exec("insert into parcel (client, status, address, created_at) values (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("error insert parcel: %w", err)
	}
	number, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error add id: %w", err)
	}
	// верните идентификатор последней добавленной записи
	return int(number), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow("select number, client, status, address, created_at from parcel where number = :number",
		sql.Named("number", number))
	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, fmt.Errorf("error getting string: %w", err)
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	rows, err := s.db.Query("select number, client, status, address, created_at from parcel where client = :client",
		sql.Named("client", client))
	if err != nil {
		return nil, fmt.Errorf("request error: %w", err)
	}
	defer rows.Close()
	// заполните срез Parcel данными из таблицы
	var res []Parcel

	for rows.Next() {
		var p Parcel
		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("error getting strings: %w", err)
		}
		res = append(res, p)
	}
	return res, nil

}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("update parcel set status = :status where number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("error updating parcel status: %w", err)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	row := s.db.QueryRow("select status from parcel where number = :number",
		sql.Named("number", number))

	p := Parcel{}
	err := row.Scan(&p.Status)
	if err != nil {
		return fmt.Errorf("error updating parcel status: %w", err)
	}
	if p.Status == ParcelStatusRegistered {
		_, err := s.db.Exec("update parcel set address = :address where number = :number",
			sql.Named("address", address),
			sql.Named("number", number))
		if err != nil {
			return fmt.Errorf("error updating parcel address: %w", err)
		}
		return nil
	}
	return fmt.Errorf("invalid parcel update status")
}

func (s ParcelStore) Delete(number int) error {
	// Получаем статус посылки
	row := s.db.QueryRow("select status from parcel where number = :number",
		sql.Named("number", number))
	p := Parcel{}
	err := row.Scan(&p.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("parcel %d not found", number)
		}
		return fmt.Errorf("error reading parcel status: %w", err)
	}

	if p.Status == ParcelStatusRegistered {
		_, err := s.db.Exec("delete from parcel where number = :number",
			sql.Named("number", number))
		if err != nil {
			return fmt.Errorf("error deleting parcel: %w", err)
		}
		return nil
	}
	return nil
}
