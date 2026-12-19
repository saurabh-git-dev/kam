#!/bin/bash
f=$1; raw=$(stat -c %s $f); gz=$(gzip -9 -c $f | wc -c); br=$(brotli -q 11 -c $f | wc -c)
python -c "print('%s raw=%.2fMB gz9=%.2fMB br11=%.2fMB' % ('$(basename $f)', $raw/1e6, $gz/1e6, $br/1e6))"
