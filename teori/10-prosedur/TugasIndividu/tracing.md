a. in p, q : integer
  Awal      : m=5, p=5, q=5   (p dan q salinan)
  p <- p*2  : p=10            (m tetap 5)
  q <- p+q  : q=10+5=15       (m tetap 5)
  Output baris ke-13: 5

b. in p : integer, in/out q : integer
  Awal      : m=q=5, p=5      (p salinan, q = m)
  p <- p*2  : p=10            (m tetap 5)
  q <- p+q  : q=10+5=15       (m ikut jadi 15)
  Output baris ke-13: 15

c. in/out p : integer, in q : integer
  Awal      : m=p=5, q=5      (p = m, q salinan)
  p <- p*2  : p=10            (m jadi 10)
  q <- p+q  : q=10+5=15       (hanya salinan, m tetap 10)
  Output baris ke-13: 10

d. in/out p, q : integer
  Awal      : m=p=q=5         (satu tempat memori yang sama)
  p <- p*2  : m=p=q=10
  q <- p+q  : q=10+10=20      (m ikut jadi 20)
  Output baris ke-13: 20