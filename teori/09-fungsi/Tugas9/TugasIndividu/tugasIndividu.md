##### 1. Soal Konversi Jarak
```
Program konversiJarak

Kamus
  km, m, cm : integer
  hasil     : real

Algoritma
  input (km)
  input (m)
  input (cm)

  hasil <- konversi(km, m, cm)

  output ("Hasil konversi = ", hasil, " cm")



function konversi(km: integer, m:interger, cm: integer) -> integer
Kamus Lokal
  Parameter km, m, cm bertindak sebagai variabel lokal

Algoritma
  return (km * 100000) + (m * 100) + cm
endfunction
```

##### 2. Soal Kuadran
```
Program kuadran

Kamus
  x, y    : integer
  letak   : string

  function kuadran(x: integer, y: integer) -> string

Algoritma
  input (x)
  input (y)

  letak <- kuadran(x, y)

  output (letak)

function kuadran(x: integer, y: integer) -> string
Algoritma
  if (x == 0 ) and (y == 0) then
    return "Titik Asal"
  else if (x == 0) then
    return "Sumbu Y"
  else if (y == 0) then
    return "Sumbu X"
  else if (x > 0) and (y > 0) then
    return "Kuadran I"
  else if (x < 0) and (y > 0) then
    return "Kuadran II"
  else if (x < 0) and (y < 0) then
    return "Kuadran III"
  else
    return "Kuadran IV"
  endif
endfunction
```

###### 3. Soal Tarif Parkir
```
Program HitungTarifParkir

Kamus
  lamaParkir  : integer
  totalTarif  : integer

  function hitungTarif(jam: integer) -> integer

Algoritma
  input (lamaParkir)
  totalTarif <- hitungTarif(lamaParkir)

  output (totalTarif)

function hitungTarif(jam: integer) -> integer
Kamus Lokal
  tarif : integer
Algoritma
  if jam <= 2 then
    tarif <- 5000
  else
    tarif <- 5000 + (jam - 2) * 3000
  return tarif
endfunction
```

###### 4. Soal Deret Kuadrat
```
Program deretKuadrat

Kamus
  n     : integer
  hasil : integer

  function jumlahDeret(n: integer) -> integer

Algoritma
  input (n)
  hasil <- jumlahDeret(n)

  output (hasil)

function jumlahDeret(n: integer) -> integer
Kamus Lokal
  total : integer
  i     : integer
Algoritma
  total <- 0
  for i <- 1 to n do
    total <- total + (i * i)
  endfor
  return total
endfunction
```

###### 5. Soal Kombinasi
```
Program kombinasi

Kamus
  x, y        : integer
  fakX, fakY  : integer
  hasilComb   : integer

  function faktorial(n: integer) -> integer
  function kombinasi(n: integer, r: integer) -> integer

Algoritma
  input (x)
  input (y)

  fakX <- faktorial(x)
  fakY <- faktorial(y)

  hasilComb <- kombinasi(x, y)

  output (fakX, " ", fakY, " ", hasilComb)

function faktorial(n: integer) -> integer
Kamus Lokal
  i, hasilFak : integer

Algoritma
  hasilFak <- 1
  for i <- 1 to n do
    hasilFak <- hasilFak * i
  endfor
  return hasilFak
endfunction

function kombinasi(n: integer, r: integer) -> integer
Kamus Lokal
  atas, bawah, temp : integer
  nBesar, rKecil : integer
Algoritma
  if n >= r then
    nBesar <- n
    rKecil <- r
  else
    nBesar <- r
    rKecil <- n
  endif

  atas <- faktorial(nBesar)
  bawah <- faktorial(rKecil) * faktorial(nBesar - rKecil)

  return atas / bawah
endfunction
```