# ADR-0019: COG-Reader `jobrunner/geotiff` ersetzt `tingold/gocog`

## Status

Akzeptiert. Löst [ADR-0013](0013-cog-reader-library.md) ab.

## Kontext

[ADR-0013](0013-cog-reader-library.md) hat `tingold/gocog` adoptiert und die Lücken in
Kauf genommen. Im Betrieb kamen weitere hinzu, und ein Fork ließ sich am Ende doch nicht
vermeiden:

- **Lokaler Fork unter `third_party/gocog`** (per `replace` eingebunden), mit drei
  Patches: Integer-Predictor (`PREDICTOR=2`), `math.Floor` statt Abschneiden in
  `PixelFromPoint` und die Behandlung von `PixelIsPoint` (Copernicus DEM, PR #296).
  Jeder Patch war ortus-Wartungslast.
- **Formate:** kein DEFLATE, kein ZSTD. Deshalb die LZW-Pflicht für Bundle-COGs.
- **Zustandsbehafteter Reader:** ein `io.ReadSeeker` pro COG. Gleichzeitige Abfragen
  brauchten pro Layer bzw. Kachel ein Lock.
- **Kein Block-Cache:** jedes `ReadWindow` dekodierte den ganzen Block neu. ortus hielt
  dafür einen eigenen 9×9-Fenster-Cache pro Kachel vor.
- **Rohwerte als Bitmuster:** Float-Bänder kamen als `uint64`-Bitmuster und brauchten
  eine Dekodierung je `DataType`. WhiteIsZero-Daten invertierte gocog, deshalb mussten
  kontinuierliche Layer sie ablehnen.
- **Abhängigkeiten:** `gocog → orb/maptile → orb/geojson → mongo-driver/bson` wurde ins
  Binary gelinkt.

## Entscheidung

**`github.com/jobrunner/geotiff` ersetzt gocog.** Die Bibliothek ist pure Go und liest
TIFF, BigTIFF, GeoTIFF und COG.

Was sie für ortus mitbringt:

- **Kompressionen:** LZW, Deflate, ZSTD, LZMA, PackBits, LERC, JPEG und WebP, mit
  Predictor 2 und 3.
- **Georeferenz wie GDAL**, einschließlich `PixelIsPoint`.
- **Werte als `float64`**, mit Vorzeichen und unverändert gespeichert (MinIsWhite wird
  nicht invertiert).
- **Nebenläufigkeit:** ein `Dataset` ist sicher für gleichzeitige Zugriffe, dekodierte
  Blöcke liegen in einem größenbegrenzten, gemeinsamen Cache.
- **Schlanke Abhängigkeiten:** nur `klauspost/compress`, `ulikunitz/xz` und
  `golang.org/x/image`.

Umsetzung im Raster-Adapter (`internal/adapters/raster`):

- `dataset.go` kapselt die Bibliothek: Öffnen, Pixel zu einer Koordinate, Bandwert.
  Andere Dateien des Adapters rufen geotiff nur über diese Hilfsfunktionen auf.
- Ein **Block-Cache pro Repository** (64 MiB) ersetzt den Fenster-Cache. Die etwa
  10 gebündelten DEM-Abfragen eines Gazetteer-Requests dekodieren weiterhin nur einen
  Block (`TestTileBlockCacheReuse`).
- Die Locks für den Reader und die Bitmuster-Dekodierung entfallen.
- **Nodata bleibt Sache des Manifests:** ortus liest den Wert unabhängig vom Nodata,
  der Maske oder dem Alpha-Band der Datei und vergleicht nur mit `nodata` aus dem
  Manifest. Das Verhalten bleibt damit wie bisher.
- Kategoriale Layer lehnen einen nicht-ganzzahligen Pixelwert mit einem Fehler ab,
  statt ihn stillschweigend abzuschneiden. 64-Bit-Integer-Bänder weisen sie schon beim
  Öffnen ab: Klassencodes über 2⁵³ würden beim Weg über `float64` gerundet.
- `gomodguard` sperrt `tingold/gocog`, damit es nicht über einen Umweg zurückkommt.

Die Bibliothek hat noch keinen getaggten Release. ortus pinnt deshalb einen Commit
(Pseudo-Version), bis v0.1.0 getaggt ist.

## Konsequenzen

**Positiv**

- Fork und `replace`-Direktive entfallen, ebenso `mongo-driver` im Binary und das
  Kopieren von `third_party/` in den Dockerfiles.
- Die LZW-Pflicht entfällt. DEFLATE und ZSTD sind durch Tests mit eigenen Fixtures
  belegt (`TestContinuousCompressionsAndTypes`); LZW bleibt eine gute Wahl.
- Signed Integer und Floats brauchen keine eigene Dekodierung mehr.

**Negativ / Risiken**

- **Vor v1.0** kann sich die API noch ändern. Die Kapselung in `dataset.go` begrenzt,
  was sich dann in ortus ändern muss.
- **Der Block-Cache belegt Speicher** (bis zu 64 MiB pro Repository), wo vorher nur ein
  9×9-Fenster pro offener Kachel lag.
