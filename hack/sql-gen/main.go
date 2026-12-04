package main

import (
	"gorm.io/gen"

	"github.com/liuyuxuan0723/go-template/internal/entity"
)

func main() {
	generator := gen.NewGenerator(gen.Config{OutPath: "internal/entity/gen"})
	generator.ApplyBasic(entity.Models()...)
	generator.Execute()
}
