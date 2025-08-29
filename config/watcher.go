package config

import (
	"errors"
	"foo/validate/util"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
)

type SchemaWatcher *fsnotify.Watcher

var once sync.Once

func watchLoop(watcher *fsnotify.Watcher, schemas *SchemaStruct, product_list *ProductList) {
	util.Print("Watcher starting...", watcher.WatchList())
	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return // chan close
			}
			util.Printf("event.Name: %v\n", event.Name)

			if skipEvent(event) {
				continue
			}

			updateSchemas(schemas, product_list)
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			util.Print("error:", err)
		}
	}
}

func updateSchemas(schemas *SchemaStruct, product_list *ProductList) {
	updated_schemas, updated_product_list := Load_schemas()
	schemas.SetValues(&updated_schemas)
	product_list.SetList(&updated_product_list)
}

func skipEvent(event fsnotify.Event) bool {
	return event.Op&fsnotify.Chmod == fsnotify.Chmod || !strings.HasSuffix(event.Name, ".cue")
}

func NewSchemaWatcher(
	schema_dir string,
	schemas *SchemaStruct,
	product_list *ProductList) (SchemaWatcher, error) {
	var is_first_run = false
	once.Do(func() { is_first_run = true })
	if !is_first_run {
		return nil, errors.New("NewSchemaWatcher can only be called once")
	}

	watcher, err := fsnotify.NewWatcher()
	util.Handle_err(err)

	defer func() {
		if recover() != nil {
			watcher.Close()
		}
	}()

	go watchLoop(watcher, schemas, product_list)

	err = watcher.Add(schema_dir)
	util.Handle_err(err)
	util.Printf("Added %s to watch list:   %v", schema_dir, watcher.WatchList())

	return watcher, nil
}
