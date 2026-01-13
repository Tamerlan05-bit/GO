#!/bin/bash
# Считаем все файлы и папки начиная с текущей директории
find . -type f -o -type d | wc -l

