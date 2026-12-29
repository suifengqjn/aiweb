#!/usr/bin/env bash

pid=`ps -ef|grep aiweb|grep -v grep|awk -F" " '{print $2}'`
kill -9 $pid
sleep 1
mv aiweb old_aiweb
mv new_aiweb aiweb
RUN_MODE=debug nohup ./aiweb 2>&1 &
sleep 2


