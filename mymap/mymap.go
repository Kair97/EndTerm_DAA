package mymap

import (
	"fmt"
	"sort"
)

type City struct {
	ID          int
	Name        string
	Population  int
	GreatPlaces []string
}

type CityMap struct {
	Cities map[string]City
	NextID int
}

func NewCityMap() CityMap {

	cities := make(map[string]City)
	nextid := 1

	return CityMap{
		Cities: cities,
		NextID: nextid,
	}

}

func (m *CityMap) CityList() []string {

	cts := make(map[int]string)
	var ids []int
	for name, val := range m.Cities {
		ids = append(ids, val.ID)
		cts[val.ID] = name
	}

	sort.Ints(ids)

	cities := make([]string, 0)
	for _, val := range ids {
		cities = append(cities, cts[val])
	}

	return cities
}

func NewCity(id int, str string) (City, error) {

	if id < 0 {
		return City{}, fmt.Errorf("Id can not be negative")
	}
	if str == "" {
		return City{}, fmt.Errorf("Add a name of the city")
	}

	return City{
		ID:   id,
		Name: str,
	}, nil

}

func (m *CityMap) AddCity(name string) error {
	if name == "" {
		return fmt.Errorf("City name can not be empty")
	}

	if _, ok := m.Cities[name]; ok {
		return fmt.Errorf("City already added")
	}

	city := City{
		ID:   m.NextID,
		Name: name,
	}

	m.Cities[name] = city
	m.NextID++

	return nil
}

func (m *CityMap) GetCityID(name string) (int, error) {
	city, exists := m.Cities[name]
	if !exists {
		return 0, fmt.Errorf("City not found")
	}

	return city.ID, nil
}
