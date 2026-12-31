/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
**/

package main

import (
	"os"

	"gitee.com/deep-spark/ix-container-runtime/cmd/ix-cdi-hook/commands"
	log "github.com/sirupsen/logrus"
)

func main() {
	app := commands.NewApp()
	if err := app.Run(os.Args); err != nil {
		log.Errorf("%v", err)
		os.Exit(1)
	}
}
