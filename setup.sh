#!/bin/bash
wget https://dl-cdn.alpinelinux.org/alpine/v3.19/releases/x86_64/alpine-minirootfs-3.19.1-x86_64.tar.gz
mkdir -p rootfs
tar -xzf alpine-minirootfs-3.19.1-x86_64.tar.gz -C rootfs
rm alpine-minirootfs-3.19.1-x86_64.tar.gz