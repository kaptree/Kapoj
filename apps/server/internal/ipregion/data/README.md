# Embedded Chinese IPv4 province data

`china_provinces_v4.bin` is a compact, province-only extraction derived from the
open-source [ip2region](https://github.com/lionsoul2014/ip2region) IPv4 xdb
dataset (`data/ip2region_v4.xdb`, Apache-2.0). It contains only sorted Chinese
IPv4 ranges merged by province label plus the province name table; foreign and
invalid ranges are not stored and are classified at lookup time.

Binary layout (little-endian):

1. 4-byte magic `KIP1`
2. `uint16` province count, followed by `uint16` length + UTF-8 bytes per name
3. `uint32` range count
4. `rangeCount` entries of `uint32 start`, `uint32 end`, `uint8 provinceIndex`
