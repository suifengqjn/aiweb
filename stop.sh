#!/usr/bin/env bash

pid=`ps -ef|grep aiweb|grep -v grep|awk -F" " '{print $2}'`
kill -9 $pid