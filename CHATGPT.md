Repository-weite Performance-Untersuchung von yq

Recherche-Stichtag: 22. August 2026
Baseline: MikeeI/yq@f6f75daf3ce2ce2b13930118f7fc06fda60f75bf⁠￼
Verifizierter Upstream: mikefarah/yq⁠￼
Upstream-HEAD am Stichtag: c14f446382944492701b16c1ddb48bb9dbe683e3⁠￼

1. Ergebnisübersicht

Baseline und Repository-Beziehung

Die Repository-Metadaten weisen MikeeI/yq ausdrücklich als Fork aus. Sowohl parent als auch source verweisen auf mikefarah/yq; die Upstream-Beziehung wurde damit nicht aus Namen oder Historie abgeleitet. Der Fork-Branch master stand am Stichtag weiterhin exakt auf dem angegebenen Commit f6f75daf…. Der Upstream-Branch master war dagegen bereits bis c14f4463… weitergelaufen.

Der Baseline-Commit selbst ist eine Dokumentationsänderung vom 8. August 2026. Er erweitert das im Fork geführte Performance-Ledger ISSUES.md⁠￼. Die dort enthaltenen Kandidaten wurden nicht ungeprüft übernommen, sondern anhand der jeweiligen Produktionspfade nachvollzogen.

War Ausführung und Messung möglich?

Quellcode-, Metadaten-, Issue-, PR- und Commit-Prüfung war über die verbundene GitHub-Quelle möglich. Eine unabhängige lokale Ausführung der Baseline war nicht möglich.

Der direkte Git-Download war in der Ausführungsumgebung wegen fehlender DNS-/Netzwerkauflösung blockiert. Außerdem waren weder der benötigte Repository-Stand noch seine Module im lokalen Modul-Cache vorhanden. Die verfügbare Umgebung war:

* Debian GNU/Linux 13, Linux 6.18.35, x86_64
* Go 1.23.2
* /usr/bin/time vorhanden
* strace, perf, hyperfine und benchstat nicht installiert
* keine lokale Benchmark- oder pprof-Ausführung

Daher stammen die nachfolgend genannten Messwerte entweder aus dem Baseline-Ledger, aus geprüften Upstream-Issues oder aus gemergten PRs. Sie sind entsprechend gekennzeichnet und wurden nicht als eigene Messung dargestellt.

Stärkste Befunde

Priorität	Befund	Baseline	Aktueller Upstream
Kritisch	Split-Ausgabedateien werden nie geschlossen; FD-Bedarf wächst mit Ergebniszahl	betroffen	weiterhin betroffen
Kritisch	load() und formatbezogene load_*()-Operatoren schließen geladene Dateien nicht	betroffen	weiterhin betroffen
Kritisch	Top-Level-Eingabedateien wurden wegen verstecktem *os.File nicht geschlossen	betroffen	am 19.08.2026 behoben
Hoch	Farbausgabe materialisiert, tokenisiert und rendert den vollständigen Output erneut; historisch extrem superlineare Laufzeiten	betroffen	weiterhin betroffen
Hoch	HCL-Kommentarinjektion scannt und kopiert den gesamten wachsenden Output je Kommentar	betroffen	kein Fix gefunden
Hoch	Einzelne Dokumente werden vollständig materialisiert; eval-all hält zusätzlich alle Dokumente und Dateien gleichzeitig	betroffen	architektonisch unverändert
Hoch	TOML-Dekodierung baut das Ergebnis über wiederholte allgemeine Evaluator-Traversierungen auf; flache Tabellen sind quellcodebelegt quadratisch	betroffen	grundlegender yq-Pfad unverändert
Mittel	Properties- und XML-Dekodierung besitzen ähnliche quadratische Aufbaupfade	betroffen	kein Fix gefunden
Mittel	JSON-Ausgabe berechnet bei deaktiviertem Debug-Logging trotzdem jeden Scalar-Pfad	betroffen	kein Fix gefunden
Mittel	Sortierung parst unveränderte Skalare erneut je Vergleich	betroffen	kein Fix gefunden
Mittel	pick, omit und verwandte Transformationen führen redundante Vollscans und teilweise doppelte tiefe Kopien aus	betroffen	kein Fix gefunden
Mittel	Bei deaktivierter YAML-Header-Vorverarbeitung wird die gelesene Eingabe zusätzlich in einem Buffer gehalten	betroffen	kein Fix gefunden
Mittel	writeString allokierte für jedes Fragment ein []byte	betroffen	am 19.08.2026 behoben

Gesamturteil

Das Performance-Risikoprofil der Baseline ist hoch. Ausschlaggebend sind nicht Mikrooptimierungen, sondern mehrere unabhängig erreichbare Ressourcen- und Skalierungsprobleme:

1. Drei unterschiedliche Datei-Ownership-Probleme existieren in der Baseline. Zwei davon bestehen auch im aktuellen Upstream weiter.
2. Die Farbausgabe hat einen offenen, historisch gemessenen Extrempfad.
3. Große Einzeldokumente bilden eine harte Speichergrenze.
4. Mehrere formatabhängige Decoder und Encoder besitzen quellcodebelegt quadratisches oder nahezu quadratisches Verhalten.
5. Es fehlt eine integrierte Performance-Benchmark-Suite, sodass solche Regressionen weder regelmäßig gemessen noch in CI begrenzt werden.

Der aktuelle Upstream ist gegenüber der Baseline verbessert, weil der normale Eingabedatei-Leak und die häufige String-Allokation behoben wurden. Das aktuelle Risiko bleibt dennoch erhöht bis hoch, vor allem für Split-Ausgabe, load()-Schleifen, erzwungene Farbausgabe, große Einzeldokumente sowie große TOML-, HCL-, XML- und Properties-Eingaben.

⸻

2. Hot-Path-Karte

2.1 CLI-Start und Konfiguration

main
  └─ cmd.New()
      ├─ Cobra-Command und Flags erzeugen
      ├─ Command über cmd.Find(args) bestimmen
      └─ Execute()
          └─ PersistentPreRunE
              ├─ Logger konfigurieren
              └─ InitExpressionParser() einmal pro Prozess

Fundstellen:

* yq.go⁠￼
* cmd/root.go⁠￼
* Flags einschließlich --split-exp, Farbe, Format, Header-Verarbeitung und Sicherheitsoptionen: cmd/root.go#L90-L220⁠￼

Skalierungsdimension: überwiegend konstante Startkosten pro Prozess. Bei vielen separaten CLI-Aufrufen werden diese Kosten wiederholt; für den Baseline-Commit liegt jedoch keine belastbare Startzeitmessung vor.

2.2 Normales eval

evaluateSequence
  ├─ configurePrinterWriter
  ├─ configureEncoder
  ├─ configureDecoder
  └─ streamEvaluator.EvaluateFiles
      ├─ Ausdruck einmal parsen
      └─ für jede Datei
          ├─ readStream
          └─ für jedes Dokument
              ├─ Decoder.Decode → vollständiger CandidateNode-Baum
              ├─ DataTreeNavigator.GetMatchingNodes
              │   └─ Operator-Dispatch und Traversierung
              └─ resultsPrinter.PrintResults
                  ├─ Encoder.Encode
                  ├─ optional colorizeAndPrint
                  └─ Flush / optional Split-Datei

Fundstellen:

* cmd/evaluate_sequence_command.go#L80-L159⁠￼
* stream_evaluator.go⁠￼
* printer.go⁠￼

Skalierung: Dateien F, Dokumente D, Knoten je Dokument N, Ergebnisse R, Ausgabebytes S. eval streamt Dokumente, aber nicht Knoten innerhalb eines Dokuments.

2.3 eval-all

evaluateAll
  └─ allAtOnceEvaluator.EvaluateFiles
      ├─ alle Dateien öffnen
      ├─ alle Dokumente vollständig dekodieren
      ├─ alle Wurzelknoten in einer Liste halten
      ├─ Ausdruck einmal auf Gesamtmenge anwenden
      └─ Ergebnisse ausgeben

Fundstellen:

* cmd/evaluate_all_command.go⁠￼
* all_at_once_evaluator.go⁠￼

Skalierung: Live-Heap mindestens proportional zur Gesamtknotenzahl aller Dateien und Dokumente, zuzüglich Evaluator-Kontexten, Ergebnislisten und Kopien.

2.4 Ausdrucksauswertung und Node-Modell

ParseExpression
  └─ Lexer → Postfix-Verarbeitung → ExpressionNode-Baum
DataTreeNavigator.GetMatchingNodes
  └─ Handler gemäß OperationType
      ├─ Traversierung
      ├─ Filter / Mapping
      ├─ Sortierung / Gruppierung
      ├─ Mutation / Zuweisung
      └─ Kopieren von CandidateNode-Teilbäumen

CandidateNode speichert Inhalt, Eltern- und Key-Zeiger, Kommentare, Tags, Style, Datei- und Dokumentmetadaten. AddKeyValueChild, AddChild und AddChildren übernehmen Ownership durch tiefe Kopien. Das schützt vor Alias- und Mutationsnebenwirkungen, erhöht aber die Kosten von Transformationsoperatoren. candidate_node.go#L65-L330⁠￼

Ein ausgewählter Blattknoten behält über Parent die Wurzel erreichbar; die Wurzel behält wiederum alle Kinder. Ein kleines Ergebnis kann damit den vollständigen Dokumentbaum bis zum Ende seines Lebenszyklus live halten.

2.5 Formatgrenzen

Format	Eingabe-/Ausgabeverhalten	Relevante Grenze
YAML	ein Dokument nach dem anderen, aber vollständiger Baum je Dokument	große Einzeldokumente; bedingter Tee-Buffer
JSON	Decoder kann mehrere JSON-Dokumente lesen, jedes vollständig als CandidateNode	Pfadkonstruktion je Scalar bei Ausgabe
TOML	vollständige Eingabe, Parserausdrücke, danach je Schlüssel DeeplyAssign	quadratischer Aufbau breiter Tabellen
HCL	vollständige Eingabe und vollständige Ausgabe	Kommentar-Reinjektion; Token je Template-Byte
XML	Tokenstrom wird erst in eigenen XML-Baum und danach in CandidateNode konvertiert	lineare Geschwistersuche; wiederholte Teilbaumkopien
CSV/TSV	jede Zelle wird als YAML-/JSON-Snippet klassifiziert; alle Zeilen in Root-Sequenz	Parserkosten pro Zelle; vollständige Materialisierung
Properties	vollständige Datei; je Property allgemeine Zuweisungstraversierung	quadratischer Aufbau breiter Key-Mengen
Split-Ausgabe	eine Datei je Ergebnis	offene Dateideskriptoren proportional zu R

⸻

3. Priorisierte Befunde

Kritisch — Split-Ausgabedateien werden nur geflusht, nie geschlossen

* Evidenzstatus: Verifizierter Fakt. Der Produktionspfad verwirft den einzigen *os.File-Handle unmittelbar nach dem Wrapping.
* Vertrauen: Hoch. Ownership- und Lifecycle-Kette sind vollständig nachvollziehbar; zusätzlich enthält das Baseline-Ledger eine Fehlerreproduktion.
* Betroffener Workload: Jeder Aufruf mit --split-exp beziehungsweise -s, insbesondere .[] oder Dokumentstreams mit Hunderten bis Tausenden Ergebnissen.
* Fundstelle:
    printer_writer.go#L28-L89⁠￼
    printer.go#L114-L165⁠￼
* Aufrufkette: evaluateSequence → resultsPrinter.PrintResults → multiPrintWriter.GetWriter → os.Create → bufio.NewWriter → Encode → Flush.
* Ursache: GetWriter gibt nur den *bufio.Writer zurück. Weder resultsPrinter noch ein anderer Eigentümer kann danach die zugrunde liegende Datei schließen.
* Kostenmodell: Offene FDs wachsen als Θ(R), wobei R die Zahl unterschiedlicher Split-Ergebnisse ist. Sobald RLIMIT_NOFILE erreicht wird, schlägt os.Create fehl. Zusätzlich bleiben Dateimetadaten und Kernelressourcen bis Finalisierung oder Prozessende gebunden.
* Messung: Nicht unabhängig wiederholt. Das Baseline-Ledger dokumentiert einen Lauf mit 300 Ergebnissen und ulimit -n 128, der mit too many open files scheiterte.
* Realer Einfluss: Batch-Splitting großer Arrays, Kubernetes-Ressourcen, Log-/Datensatzexporte und Multi-Dokument-Dateien können zuverlässig die üblichen FD-Grenzen erreichen.
* Korrektur: Der Split-Writer muss Eigentum über Writer und Closer zurückgeben. PrintResults muss nach erfolgreichem Flush schließen und bei Encode-/Flush-Fehlern ebenfalls einen Close-Versuch ausführen. Caller-eigene Writer wie stdout dürfen nicht geschlossen werden.
* Alternativen: Ein begrenzter LRU-Pool offener Split-Dateien wäre nur nötig, wenn dieselbe Datei mehrfach appendend beschrieben werden soll. Im aktuellen „eine Datei je Ergebnis“-Pfad ist unmittelbares Schließen einfacher und sicherer.
* Semantische Risiken: Fehlerpriorisierung bei gleichzeitigem Encode-, Flush- und Close-Fehler; bestehende Split-Pfad- und No-overwrite-Semantik; Dateimodus und Verzeichniserzeugung.
* Verifikation:

rm -rf /tmp/yq-split && mkdir -p /tmp/yq-split
python3 - <<'PY' >/tmp/items.yml
print("\n".join(f"- item-{i}" for i in range(300)))
PY
(
  ulimit -n 128
  GOGC=off ./yq '.[]' /tmp/items.yml \
    --split-exp '"/tmp/yq-split/" + ($index | tostring) + ".yml"'
)

    Dazu ein Go-Regressionstest, der vor und nach PrintResults die offenen FDs zählt und GC deaktiviert.
* Duplikatstatus: Für die geprüften Suchabfragen wurde kein entsprechender Issue oder Fix-PR gefunden. PR #2717⁠￼ betrifft andere Split-Datei-Semantik und schließt diesen Lifecycle nicht. Der aktuelle Upstream enthält noch denselben Code: current printer_writer.go⁠￼.
* Urteil: Sofort implementieren.

⸻

Kritisch — load() und load_*() leaken eine Eingabedatei je Auswertung

* Evidenzstatus: Verifizierter Fakt für den fehlenden Close; Schlussfolgerung für die erreichbare Ressourcenerschöpfung.
* Vertrauen: Hoch. Der Aufruf ist synchron, der Dateihandle ist nach Rückkehr nicht mehr nötig und es existiert kein anderer Eigentümer.
* Betroffener Workload: Ausdrücke wie .[] | load(.), .[] |= load(.), load_xml(...), load_props(...) oder andere formatbezogene Loader über viele Kandidaten.
* Fundstelle: operator_load.go#L29-L65⁠￼
* Aufrufkette: Ausdruck → loadOperator → je Matching Candidate Dateinamen evaluieren → loadWithDecoder → os.Open → bufio.NewReader → readDocuments → Rückgabe des Dokumentbaums.
* Ursache: loadWithDecoder ruft nach os.Open weder defer safelyCloseFile(file) noch eine gleichwertige Cleanup-Funktion auf. Das gilt auch für Fehlerpfade aus readDocuments.
* Kostenmodell: Offene FDs wachsen als Θ(C), wobei C die Zahl ausgeführter Loader-Aufrufe ist. Der Operator kann innerhalb einer einzigen Expression für jedes Arrayelement oder jeden rekursiv gefundenen Knoten aufgerufen werden.
* Messung: Nicht gemessen. Die Ressourcenakkumulation folgt direkt aus dem fehlenden Close; der genaue Punkt der Erschöpfung hängt von FD-Limit und GC-Verhalten ab.
* Realer Einfluss: Konfigurationszusammenführung über Dateilisten, rekursive Includes, Stapelkonvertierungen und lang laufende Library-Prozesse.
* Korrektur: Unmittelbar nach erfolgreichem os.Open:

defer safelyCloseFile(file)

    Der vollständige Decoderlauf findet synchron innerhalb der Funktion statt; der zurückgegebene CandidateNode benötigt die Datei nicht.
* Alternativen: Rückgabe eines ReadCloser an den Aufrufer wäre unnötig kompliziert und würde Ownership über mehrere Abstraktionsschichten verteilen.
* Semantische Risiken: Gering. Zu prüfen sind lediglich Decoder, die möglicherweise lazy vom Reader lesen. Die untersuchten Decoder werden durch readDocuments vollständig bis EOF abgearbeitet.
* Verifikation:

rm -rf /tmp/yq-load && mkdir /tmp/yq-load
for i in $(seq 1 100); do
  printf 'value: %s\n' "$i" >"/tmp/yq-load/$i.yml"
done
python3 - <<'PY' >/tmp/load-files.yml
for i in range(1, 101):
    print(f'- "/tmp/yq-load/{i}.yml"')
PY
(
  ulimit -n 64
  GOGC=off ./yq '.[] | load(.)' /tmp/load-files.yml >/dev/null
)

* Duplikatstatus: In den geprüften Issue-/PR-Suchen wurde kein Duplikat gefunden. Der aktuelle Upstream ist weiterhin betroffen: current operator_load.go#L29-L65⁠￼.
* Urteil: Sofort implementieren.

⸻

Kritisch — Normale Eingabedateien wurden in der Baseline nicht geschlossen

* Evidenzstatus: Verifizierter Fakt mit reproduziertem Fehler und gemergtem Upstream-Fix.
* Vertrauen: Hoch.
* Betroffener Workload: yq eval EXP file1 file2 ... und eval-all mit vielen Dateien, besonders bei wenig Ergebnisallokation oder deaktivierter GC.
* Fundstelle:
    utils.go#L35-L55⁠￼
    stream_evaluator.go#L49-L68⁠￼
    all_at_once_evaluator.go#L48-L65⁠￼
* Aufrufkette: EvaluateFiles → readStream → os.Open → Rückgabe eines *bufio.Reader → späterer Close-Type-Switch nur auf *os.File.
* Ursache: Durch das Wrapping ging die Close-Fähigkeit an der API-Grenze verloren.
* Kostenmodell: Θ(F) offene FDs bis GC-Finalisierung oder Prozessende.
* Messung: Upstream-Issue #2796⁠￼ reproduzierte den Fehler mit niedrigem FD-Limit und GOGC=off. Der Fix-PR ergänzte unter anderem einen 50-Dateien-Test; vor dem Fix stieg der FD-Bestand im Test von 6 auf 56.
* Realer Einfluss: Viele kleine Dateien sind ein typischer yq-Workload, etwa CI-Konfigurationen, Helm-/Kubernetes-Verzeichnisse und Repository-Migrationen.
* Korrektur: Bereits im Upstream umgesetzt: Reader und Cleanup-Callback werden gemeinsam zurückgegeben und am zuständigen Dateiloop ausgeführt.
* Alternativen: Ein io.ReadCloser wäre ebenfalls möglich. Der Cleanup-Callback deckt zusätzlich stdin ohne Close ab.
* Semantische Risiken: Fehlerbehandlung beim Close und stdin-Ownership.
* Verifikation: Upstream-Regressionstest mit GC aus und FD-Zählung übernehmen.
* Duplikatstatus: Behoben durch PR #2808⁠￼, Commit cb7b707457a3c963a3f16d3075b4cbea2989535b⁠￼, gemergt am 19. August 2026.
* Urteil: Für die Baseline zwingend backporten oder den Fork auf den aktuellen Upstream rebasen.

⸻

Hoch — Farbausgabe besitzt einen extrem teuren vollständigen Reparse-/Render-Pfad

* Evidenzstatus: Verifizierter Fakt für die Architektur; verifizierte historische Fremdmessungen; Schlussfolgerung für die exakte Baseline-Größenordnung.
* Vertrauen: Hoch, weil der Quellpfad im aktuellen Upstream bytegleich fortbesteht und der offene Issue starke Messdaten enthält.
* Betroffener Workload: Große YAML-/JSON-Ausgaben an ein Terminal oder mit erzwungenem -C; schon einige Tausend Zeilen können problematisch sein.
* Fundstelle:
    encoder_yaml.go#L30-L83⁠￼
    color_print.go#L19-L64⁠￼
* Aufrufkette: Encoder → vollständige Ausgabe in bytes.Buffer → colorizeAndPrint → string(yamlBytes) → goccy/go-yaml/lexer.Tokenize → printer.PrintTokens → vollständiger Ergebnisstring → Write.
* Ursache: Farbinformation wird nicht während der vorhandenen Serialisierung erzeugt. Stattdessen wird die bereits serialisierte Ausgabe vollständig ein zweites Mal lexikalisch analysiert und vollständig neu gerendert.
* Kostenmodell: Mindestens Θ(S) zusätzlicher Live-Speicher für den unkolorierten Output und weitere Θ(S)-große Darstellungen für Tokens und kolorierten Output. Die konkrete Bibliotheksimplementierung zeigte historisch deutlich schlechteres als lineares CPU-Verhalten.
* Messung: Offener Issue #1162⁠￼:
    * Version 4.24.2, macOS: -C 36,762 s gegenüber -M 0,382 s.
    * Spätere Linux-Messreihe:
        ohne Farben bei 1.091 / 2.191 / 4.157 Zeilen: 0,044 / 0,076 / 0,138 s;
        mit Farben: 1,759 / 14,386 / 93,44 s.
        Die Messungen stammen aus verschiedenen Umgebungen und dürfen nicht zu einer gemeinsamen statistischen Reihe zusammengezogen werden. Innerhalb der zweiten Reihe ist die Skalierung dennoch klar extrem superlinear.
* Realer Einfluss: Interaktive Analyse großer Dateien, CI-Logs mit erzwungener Farbe, Terminal-Pager und Diagnoseausgaben.
* Korrektur: Farbinformation beim Encodieren oder in einem streamingfähigen linearen Highlighter erzeugen. Eine vollständige zweite YAML-Lexing-/Printing-Pipeline ist zu vermeiden.
* Alternativen:
    1. Streaming-Highlighter über den Encoderoutput: geringerer Speicher, mittleres Implementierungsrisiko.
    2. Encoder erweitert direkt um Tokenklassifikation: beste Laufzeit, stärkste Kopplung.
    3. Nur String-/Byte-Kopien reduzieren: einfach, beseitigt aber nicht den dominanten Algorithmus.
* Semantische Risiken: Kommentare, Blockskalare, Anchors, Aliase, Tags, Escape-Sequenzen, mehrzeilige Strings, CRLF und exakte ANSI-Reset-Positionen.
* Verifikation: Skalierungsreihen für 1k, 2k, 4k, 8k und 16k Zeilen, jeweils -C und -M, zehn Wiederholungen; CPU- und Allokationsprofile der reinen colorizeAndPrint-Funktion.
* Duplikatstatus: Issue #1162 ist weiterhin offen. Kein zugehöriger Fix-PR wurde gefunden. Der aktuelle Upstream enthält denselben color_print.go-Blob: c14f4463/color_print.go⁠￼.
* Urteil: Fokussiert messen und anschließend priorisiert neu implementieren.

⸻

Hoch — HCL-Kommentarinjektion scannt und kopiert den Gesamtoutput je Kommentar

* Evidenzstatus: Verifizierter Fakt mit im Baseline-Ledger dokumentierter Skalierungsreihe.
* Vertrauen: Hoch für die Root Cause, mittel für die allgemeine End-to-End-Größenordnung, weil Umgebungs- und Streuungsdaten fehlen.
* Betroffener Workload: Ausgabe nach HCL mit vielen HeadComment-Einträgen, insbesondere breite Konfigurationsdateien mit Hunderten oder Tausenden Attributen.
* Fundstelle: encoder_hcl.go#L174-L242⁠￼
* Aufrufkette: hclEncoder.Encode → vollständiges HCL rendern → injectComments → für jeden Kommentar Regex erzeugen → gesamten Output durchsuchen → neuen Builder erzeugen → Prefix, Kommentar und Suffix kopieren.
* Ursache: Kommentare werden erst nach der vollständigen Serialisierung anhand textueller Schlüsselpositionen zurückinjiziert.
* Kostenmodell: Θ(C \cdot S) Scankosten und ähnlich große Kopierarbeit, mit Kommentaren C und Outputgröße S. Wenn beide mit der Attributzahl wachsen, nähert sich der Pfad quadratischem Verhalten.
* Messung: Das Baseline-Ledger nennt für 500 / 1.000 / 2.000 kommentierte Attribute 0,11 / 0,57 / 2,12 s. Vierfache Größe führte damit zu ungefähr neunzehnfacher Zeit. Wiederholungszahl, CPU, Go-Version und RSS fehlen.
* Realer Einfluss: Generierte Terraform-/HCL-Dateien, HCL-Roundtrips und kommentierte Konfigurationsbestände.
* Korrektur: Schlüssel-/Blockpositionen in einem einzigen lexikalischen Pass bestimmen, Einfügungen nach Offset sortieren und den Output einmal schreiben. Noch besser wäre die Kommentarplatzierung während des HCL-Tokenaufbaus.
* Alternativen: Vorkompilierte Regexe reduzieren nur Regex-Kompilation, nicht die wiederholten Vollscans und Kopien.
* Semantische Risiken: Doppelte oder gleichnamige Schlüssel in verschiedenen Blöcken, Labels, verschachtelte Mappings, quoted identifiers, Kommentarreihenfolge und genaue Leerzeilenposition.
* Verifikation: Separater Benchmark für injectComments, anschließend End-to-End -o=hcl mit 0 %, 10 %, 50 % und 100 % kommentierten Attributen.
* Duplikatstatus: Keine entsprechende Issue-, PR- oder Commit-Arbeit in den geprüften Upstream-Suchen gefunden.
* Urteil: Nach einer isolierten Reproduktion implementieren; die algorithmische Ursache ist bereits hinreichend klar.

⸻

Hoch — Vollständige Dokumentmaterialisierung setzt eine harte Speichergrenze

* Evidenzstatus: Verifizierter architektonischer Fakt; historische Nutzermessungen belegen die praktische Relevanz, nicht die genaue Baseline-Größe.
* Vertrauen: Hoch.
* Betroffener Workload: Sehr große einzelne YAML-/JSON-/XML-/CSV-Dokumente, insbesondere Root-Arrays mit vielen Elementen; sämtliche eval-all-Aufrufe über viele Dateien.
* Fundstelle:
    stream_evaluator.go⁠￼
    all_at_once_evaluator.go⁠￼
    candidate_node.go#L65-L110⁠￼
* Aufrufkette: Reader → formatbezogener Decoder → vollständiger CandidateNode-Graph → Evaluator → Ergebnislisten → Encoder.
* Ursache: CandidateNode bildet die vollständige Dokumentstruktur einschließlich Schlüsselobjekten, Metadaten, Kommentaren und Eltern-/Key-Zeigern ab. Die allgemeine Ausdruckssprache erlaubt Rückwärtsnavigation, Mutation, Aliase und beliebige Traversierung und setzt damit einen vollständigen Baum voraus.
* Kostenmodell: Für normales eval mindestens Θ(N) Live-Heap pro Dokument. Bei eval-all mindestens Θ(\sum N_i) über alle Dokumente und Dateien. Kopieroperatoren und Ergebnislisten können darüber hinaus weitere vollständige Teilbäume halten.
* Messung: Issue #1215⁠￼ dokumentiert für Version 4.16.2 eine 202-MB-YAML-Datei, mehr als 3:49 Minuten Laufzeit ohne Abschluss und ungefähr 10 GB Speicher; auf einem anderen System wurden 16–17 GB genannt. Der Maintainer bestätigte dort das vollständige Einlesen eines Dokuments. Diese Werte stammen von einer älteren YAML-Implementierung und sind keine Baseline-Messung.
* Realer Einfluss: 1–2-GB-Root-Arrays können nicht stückweise verarbeitet werden. In #1381⁠￼ wurde bestätigt, dass nur durch --- getrennte Dokumente nacheinander gelesen werden; ein großes Array innerhalb eines Dokuments bleibt vollständig im Speicher.
* Korrektur: Kein allgemeiner lokaler Patch. Sinnvoll ist ein eingeschränkter Streaming-Ausführungsmodus für nachweislich streambare Expressionen und Formate, etwa Root-Array-Iteration, einfache Projektion und Filter ohne Parent-/Root-Zugriff, Mutation, Sortierung, Gruppierung oder Cross-Element-Abhängigkeit.
* Alternativen: Dokumente extern in YAML-Streams beziehungsweise NDJSON umformen; dies ist ein Workaround, keine yq-interne Lösung.
* Semantische Risiken: Reihenfolge, Kommentare, Anchors/Aliase, parent, path, root, Updates, sort, group_by, unique, Aggregationen und eval-all.
* Verifikation: RSS-Skalierungsreihe mit 10, 25, 50, 100, 200 und 400 MB großen Root-Arrays; getrennte Profile für Parse, CandidateNode-Konversion, Evaluation und Ausgabe.
* Duplikatstatus: #1215 ist offen; #1381 wurde als Supportfrage geschlossen, bestätigt aber die Architekturgrenze.
* Urteil: Als dokumentierte Skalierungsgrenze behandeln und langfristig einen eingeschränkten Streamingmodus entwerfen.

⸻

Hoch — TOML-Dekodierung ist für breite Tabellen quellcodebelegt quadratisch

* Evidenzstatus: Verifizierter Fakt für das asymptotische Verhalten; historische Messung für die praktische Relevanz.
* Vertrauen: Hoch für Θ(N^2) bei flachen, unterschiedlichen Schlüsseln; mittel für den Anteil an heutigen End-to-End-Laufzeiten.
* Betroffener Workload: Große uv.lock-, Cargo-, Tooling- oder generierte TOML-Dateien mit vielen Einträgen in derselben Tabelle.
* Fundstelle:
    decoder_toml.go⁠￼
    data_tree_navigator.go#L20-L42⁠￼
    operator_traverse_path.go#L192-L238⁠￼
* Aufrufkette: vollständige TOML-Eingabe → TOML-Parserausdrücke → je Schlüssel/Wert DeeplyAssign → allgemeiner Zuweisungs-ExpressionTree → Traversierung des bereits aufgebauten Mappings.
* Ursache: Der Decoder besitzt keinen lokalen Builder oder Key-Index. Jeder neue flache Schlüssel durchsucht die wachsende Content-Liste linear.
* Kostenmodell: Für N unterschiedliche flache Schlüssel entstehen ungefähr 1+2+\dots+N Schlüsselvergleiche, also Θ(N^2). Verschachtelte Pfade multiplizieren dies mit ihrer Pfadlänge.
* Messung: Offener Issue #2597⁠￼ nennt für Version 4.52.2 und eine 2.874-zeilige uv.lock:
    * TOML direkt über yq nach YAML: 1,916 s real.
    * Python tomllib nach JSON und danach yq JSON nach YAML: etwa 0,35 s insgesamt; der yq-JSON-Teil 0,222 s.
        Das ist kein kontrollierter Parser-A/B-Vergleich, zeigt aber einen großen TOML-spezifischen Anteil.
* Realer Einfluss: TOML-Dateien mit mehreren Tausend Schlüsseln sind praktisch üblich.
* Korrektur: Decoder-lokaler, order-preserving Builder mit einem skalaren Key-Index pro Mapping. Erst nach vollständigem Aufbau müssen Parent-, Key- und EncodeHint-Metadaten finalisiert werden.
* Alternativen: Einen speziellen Fast Path nur für flache Tabellen einzuführen wäre einfacher, ließe aber verschachtelte Tabellen und Properties mit demselben Problem zurück.
* Semantische Risiken: Dotted keys, Arrays of tables, Inline-Tables, Reihenfolge, Kommentare, Re-Definition-Fehler, Zeit-/Datumswerte und EncodeHint.
* Verifikation: Generierte flache und verschachtelte TOML-Reihen mit 250 bis 16.000 Schlüsseln; go test -benchmem, CPU-Profil und Vergleich gegen JSON-Aufbau.
* Duplikatstatus: #2597 ist offen. PR #2754⁠￼ aktualisierte go-toml auf eine neu implementierte Parsergeneration; die Baseline verwendet bereits go-toml/v2 v2.4.3. Diese Dependency-Änderung kann Parserkosten reduzieren, beseitigt aber nicht yqs wiederholtes DeeplyAssign.
* Urteil: Zuerst auf der Baseline neu messen, danach zusammen mit dem Properties-Builder korrigieren.

⸻

Mittel — Properties-Dekodierung wiederholt denselben quadratischen Aufbau

* Evidenzstatus: Verifizierter Quellcodebefund, nicht gemessen.
* Vertrauen: Mittel bis hoch.
* Betroffener Workload: Große .properties-Dateien mit vielen flachen oder gemeinsam präfigierten Schlüsseln.
* Fundstelle: decoder_properties.go#L95-L165⁠￼
* Aufrufkette: vollständige Datei → properties.LoadString → Schleife über alle Keys → optional allgemeine Assignment-Auswertung für Kommentare → DeeplyAssign für den Wert.
* Ursache: Jeder Property-Key wird durch den allgemeinen Evaluator in einen wachsenden Mapping-Baum eingefügt.
* Kostenmodell: Flache unterschiedliche Keys führen wie bei TOML zu Θ(N^2). Properties mit Kommentaren können pro Key einen zweiten Traversierungs-/Zuweisungspfad ausführen.
* Messung: Nicht gemessen.
* Realer Einfluss: Spring-Boot-, Java- und generierte Konfigurationsdateien können Tausende Properties enthalten.
* Korrektur: Gemeinsamer order-preserving Decoder-Builder mit TOML, aber formatbezogener Fehler- und Kommentarlogik.
* Alternativen: Temporärer Go-Map-Builder plus abschließende Sortierung würde die Originalreihenfolge gefährden.
* Semantische Risiken: Numerische Path-Segmente, Array-Bracket-Option, Typinferenz, Kommentare und vorhandene Konfliktsemantik.
* Verifikation: 1k–64k flache Keys sowie tief gemeinsame Präfixe messen; Output- und Kommentargleichheit prüfen.
* Duplikatstatus: Keine relevante Issue- oder PR-Arbeit gefunden.
* Urteil: Gemeinsam mit TOML benchmarken; bei bestätigter Skalierung denselben Builder abstrahieren.

⸻

Mittel — XML-Dekodierung besitzt zwei unabhängige quadratische Worst Cases

* Evidenzstatus: Verifizierter Quellcodebefund, nicht gemessen.
* Vertrauen: Mittel.
* Betroffener Workload: XML mit vielen verschieden benannten Geschwistern oder sehr tiefen Elementketten.
* Fundstelle:
    decoder_xml.go#L30-L156⁠￼
    decoder_xml.go#L183-L221⁠￼
* Aufrufkette: encoding/xml.Decoder → eigener xmlNode-Baum → AddChild gruppiert nach Elementname → rekursive Konversion nach CandidateNode → AddChild/AddKeyValueChild.
* Ursache:
    1. xmlNode.AddChild durchsucht für jedes neue Element linear alle bisher bekannten Geschwistergruppen.
    2. Die rekursiv gebauten CandidateNode-Teilbäume werden bei jeder Aufnahme in den Elternknoten erneut tief kopiert.
* Kostenmodell: N unterschiedlich benannte Geschwister ergeben Θ(N^2) Namensvergleiche. Eine Kette der Tiefe D kann wegen wiederholter Kopie bereits gebauter Nachkommen Θ(D^2) Kopierarbeit erzeugen.
* Messung: Nicht gemessen.
* Realer Einfluss: Maschinengeneriertes XML, Schemas, Berichte und XML mit stark variierenden Elementnamen.
* Korrektur:
    1. Index map[string]*xmlChildrenKv neben der geordneten Slice.
    2. Decoder-interner „adopt owned child“-Pfad, der Parent/Key setzt, ohne einen frisch gebauten, exklusiv besessenen Teilbaum nochmals zu kopieren.
* Alternativen: Nur die Geschwistersuche zu indexieren hilft breiten, nicht aber tiefen Dokumenten.
* Semantische Risiken: Reihenfolge, Gruppierung gleichnamiger Elemente, Comments, Attribute, Namespace-Verhalten und Content-/Directive-Namen.
* Verifikation: Separate breite und tiefe XML-Reihen, -benchmem, Heapprofile und Outputvergleich.
* Duplikatstatus: Keine relevante Issue- oder PR-Arbeit gefunden.
* Urteil: Zuerst fokussiert messen.

⸻

Mittel — Deaktiviertes Debug-Logging konstruiert bei JSON-Ausgabe jeden Scalar-Pfad

* Evidenzstatus: Verifizierter Fakt, nicht gemessen.
* Vertrauen: Hoch für die unnötige Arbeit, mittel für ihren End-to-End-Anteil.
* Betroffener Workload: YAML-/JSON-Bäume mit vielen Scalar-Blättern, ausgegeben als JSON, bei normal deaktiviertem Debug-Logging.
* Fundstelle:
    candidate_node.go#L207-L239⁠￼
    candidate_node.go#L319-L350⁠￼
    candidate_node_json.go#L121-L160⁠￼
* Aufrufkette: JSON-Encoder → CandidateNode.MarshalJSON → Scalar → GetValueRep → Argumentauswertung für Debugf → GetNicePath → rekursive GetPath.
* Ursache: Go wertet Funktionsargumente aus, bevor Logger.Debugf intern den Log-Level prüft. Die teure Pfadkonstruktion liegt damit außerhalb des Guards.
* Kostenmodell: Zusätzliche Pfadtraversierung und Formatierungsallokationen je Scalar; ungefähr Θ(L \cdot D) bei L Blättern und mittlerer Tiefe D.
* Messung: Nicht gemessen.
* Realer Einfluss: JSON-Ausgabe ist ein häufiger Pfad; tiefe Konfigurationsbäume und große Scalar-Mengen verstärken die Kosten.
* Korrektur: Log-Level vor der Pfadkonstruktion prüfen oder eine lazy Logging-API verwenden.
* Alternativen: Nur n.Value loggen wäre schneller, würde aber Debug-Diagnostik verschlechtern.
* Semantische Risiken: Keine Nutzdatenänderung; nur identische Debugausgabe sicherstellen.
* Verifikation: Benchmark von MarshalJSON auf breiten und tiefen Bäumen mit Debug an/aus; Allokationen und CPU-Profil.
* Duplikatstatus: Kein Issue oder Fix-PR gefunden.
* Urteil: Nach einem kleinen Benchmark implementieren; geringes Änderungsrisiko.

⸻

Mittel — Sortierung parst unveränderte Operanden bei jedem Vergleich erneut

* Evidenzstatus: Verifizierter Quellcodebefund, nicht gemessen.
* Vertrauen: Hoch für die Wiederholung, mittel für den End-to-End-Anteil.
* Betroffener Workload: sort, sort_by und daraus aufgebaute Gruppierungen auf großen Arrays mit numerischen Strings, Custom Tags oder Zeitstempeln.
* Fundstelle: operator_sort.go#L73-L180⁠￼
* Aufrufkette: Sort-Key einmal je Element evaluieren → sort.Stable → Comparator Θ(N\log N) mal → Tag-Inferenz und Parse von Integer, Float oder Timestamp.
* Ursache: Die während eines Sortierlaufs unveränderten Operanden besitzen keine normalisierte, gecachte Repräsentation.
* Kostenmodell: Θ(N\log N) Vergleiche multipliziert mit Parserkosten und möglichen Snippet-Parser-Aufrufen für Custom Tags.
* Messung: Nicht gemessen.
* Realer Einfluss: Große Listen, Logdaten, Zeitreihen und numerisch sortierte Konfigurationen.
* Korrektur: Pro Sortierlauf lazy normalisierte Sort-Keys am sortableNode speichern.
* Alternativen: Eager Normalisierung aller Elemente ist einfacher, kann aber Fehler und Warnungen für Werte erzeugen, die aufgrund des Vergleichsverlaufs bislang nie geparst würden.
* Semantische Risiken: Stabile Reihenfolge, Custom-Tag-Fallback, Warnzeitpunkt, Fehler-/Panikzeitpunkt, Datumsformat und gemischte Typen.
* Verifikation: Numerische, Zeitstempel-, Custom-Tag- und gemischte Datensätze bei 100–100.000 Elementen; Diagnoseparität separat testen.
* Duplikatstatus: Kein relevanter Issue oder PR gefunden.
* Urteil: Zuerst Comparator-Benchmark und Diagnoseparität herstellen.

⸻

Mittel — pick, omit und collect_object führen redundante Scans und tiefe Kopien aus

* Evidenzstatus: Verifizierter Quellcodebefund, nicht gemessen.
* Vertrauen: Hoch für die zusätzlichen Kopien; mittel für die Gesamtwirkung.
* Betroffener Workload: Breite Mappings, große ausgewählte Teilbäume und viele angefragte beziehungsweise ausgelassene Schlüssel.
* Fundstelle:
    operator_pick.go#L8-L46⁠￼
    operator_omit.go#L8-L37⁠￼
    operator_collect_object.go⁠￼
    candidate_node.go#L276-L331⁠￼
* Aufrufkette: Schlüssel-/Elementauswahl → explizites Copy → Aufbau eines Replacement-Nodes → AddChildren → zweites Copy.
* Ursache: Der Operator kopiert vor der Übergabe, obwohl die finale Ownership-Grenze in AddChild beziehungsweise AddKeyValueChild bereits kopiert.
* Kostenmodell: Ausgewählte Teilbäume werden bis zu zweimal vollständig kopiert. Zusätzlich führt pick je gesuchtem Schlüssel einen linearen Map-Scan und omit je Map-Eintrag einen linearen Scan der Omit-Liste aus. Für K Schlüssel und M Map-Einträge entsteht O(K\cdot M) Vergleichsarbeit.
* Messung: Nicht gemessen.
* Realer Einfluss: Transformationen großer Kubernetes-, OpenAPI- oder generierter Mapping-Strukturen.
* Korrektur: Zuerst die vorgezogenen Copy-Aufrufe entfernen und die existierende Ownership-Kopie beibehalten. Key-Indizes nur operatorspezifisch und mit semantischem Fallback ergänzen.
* Alternativen: Ein globaler Index über (Tag, Value) ist nicht korrekt für komplexe Keys, Custom Tags, Nulls und die unterschiedlichen Gleichheitsregeln.
* Semantische Risiken: Isolation zwischen Eingabe und Ergebnis, Parent-/Key-Zeiger, Reihenfolge, Kommentare, Aliase, doppelte Schlüssel und Rich-Key-Gleichheit.
* Verifikation: -benchmem mit kleinen/großen Teilbäumen; Mutationstests, die nach der Operation Eingabe und Ergebnis unabhängig verändern.
* Duplikatstatus: Keine Upstream-Arbeit gefunden.
* Urteil: Die doppelte Kopie fokussiert messen; globale Map-Indizes vorerst nicht implementieren.

⸻

Mittel — YAML-Decoder hält bei deaktivierter Header-Vorverarbeitung die gelesene Eingabe zusätzlich fest

* Evidenzstatus: Verifizierter Quellcodebefund, nicht gemessen.
* Vertrauen: Mittel bis hoch.
* Betroffener Workload: Große YAML-Streams mit deaktiviertem --header-preprocess, darunter der YAML-load()-Pfad, dessen Präferenzen LeadingContentPreProcessing: false setzen.
* Fundstelle:
    decoder_yaml.go⁠￼
    operator_load.go#L10-L20⁠￼
* Aufrufkette: yamlDecoder.Init → io.TeeReader(reader, &bufferRead) → YAML-Parser liest Eingabe → Buffer behält dieselben Bytes für einen möglichen Comments-only-Fallback.
* Ursache: Der Fallback-Puffer wird auch nach erfolgreichem realen Dokument nicht verworfen beziehungsweise begrenzt.
* Kostenmodell: Bis zu ungefähr eine zusätzliche Eingabegröße an Live-Bytes neben Parser- und CandidateNode-Speicher; bei Streams kann der Puffer weiterwachsen.
* Messung: Nicht gemessen.
* Realer Einfluss: Große load()-Dateien und explizit deaktivierte Header-Vorverarbeitung.
* Korrektur: Comments-only-Erkennung mit begrenztem Prefix-Buffer oder frühzeitiger Freigabe nach dem ersten realen YAML-Token. Alternativ temporäres Spooling oberhalb einer Schwelle.
* Alternativen: Immer Header-Vorverarbeitung aktivieren verändert Leading-Content-Semantik und ist daher kein transparenter Fix.
* Semantische Risiken: Nur-Kommentar-Dateien, Dokumentseparatoren, CRLF, führende Kommentare und leere Dokumente.
* Verifikation: RSS- und Heapprofile für 10–500-MB-Dateien mit Header-Verarbeitung an/aus und mit Comments-only-Eingaben.
* Duplikatstatus: Kein Upstream-Issue oder Fix gefunden.
* Urteil: Fokussiert messen; bei bestätigter Verdoppelung korrigieren.

⸻

Mittel — writeString allokiert in der Baseline je Fragment; im Upstream behoben

* Evidenzstatus: Verifizierter Fakt mit Escape-Analyse und Mikrobenchmark.
* Vertrauen: Hoch für die lokale Verbesserung, niedrig bis mittel für den End-to-End-Effekt.
* Betroffener Workload: Alle Encoderpfade, die viele kleine Stringfragmente über writeString ausgeben.
* Fundstelle: utils.go#L52-L55⁠￼
* Aufrufkette: Encoder → writeString(writer, txt) → writer.Write([]byte(txt)).
* Ursache: Die string-zu-[]byte-Konvertierung entkommt im damaligen Interfacepfad auf den Heap.
* Kostenmodell: Eine Allokation und Kopie je Fragment.
* Messung: PR #2809 nennt für einen 51-Byte-String auf ARM64:
    * vorher 133,5 ns/op, 64 B/op, 1 alloc/op
    * danach 26,4 ns/op, 0 B/op, 0 alloc/op
        Ein End-to-End-Effekt wurde im PR ausdrücklich nicht behauptet.
* Realer Einfluss: Breite Outputs mit vielen Fragmenten; bei großen Parser-/Evaluator-Kosten wahrscheinlich sekundär.
* Korrektur: Bereits umgesetzt mit io.WriteString, wodurch *bufio.Writer.WriteString ohne Zwischenkonvertierung verwendet werden kann. Die Go-Standardbibliothek definiert dafür io.StringWriter und bufio.Writer.WriteString. Abruf: 22. August 2026. 
* Semantische Risiken: Kurze Writes und Fehlerweitergabe müssen identisch bleiben.
* Duplikatstatus: Issue #2807⁠￼, PR #2809⁠￼, Commit 5c302ee313dab3cb22a09397e0a24b3fa06f8501⁠￼.
* Urteil: In die Baseline übernehmen, aber nicht als Haupt-Performanceprojekt behandeln.

⸻

4. Weitere messpflichtige Kandidaten

Diese Kandidaten sind plausibel und quellcodegestützt, erreichen aber ohne fokussierte Messung noch nicht dieselbe Priorität:

Kandidat	Evidenz und Kostenmodell	Risiko / nächster Test	Urteil
HCL-Template: ein Token je Byte	encodeTemplateAttribute erzeugt für normale Literalbytes jeweils Token und Byte-Slice. O(L) Objekte für Literallänge L. encoder_hcl.go#L387-L445⁠￼	Maximale Literalruns zwischen Interpolationen bündeln; UTF-8-, Escape- und Interpolationsparität testen.	Mittel, zuerst -benchmem
Stringinterpolation reparst stabile Segmente je Candidate	Jedes \(expression) wird für jeden Matching Candidate erneut über ParseExpression lexed und geparst. operator_strings.go#L28-L139⁠￼	AST-Sharing ist wegen Parent-Links und potenzieller Mutation nicht ohne Clone/Immutability sicher.	Mittel, Parserbenchmark und Ownership-Design
Regex-Matches führen Engine zweimal aus	Strings und Indizes werden mit getrennten Regex-Aufrufen ermittelt. operator_strings.go#L286-L330⁠￼	Strings aus einem einzigen Indexlauf rekonstruieren; unmatched groups, UTF-8-Byteoffsets und Named Groups testen.	Mittel bis niedrig
CSV/TSV parst jede Zelle als Snippet	convertToNode ruft pro Zelle parseSnippet auf; anschließend wird der gesamte Datensatz materialisiert. decoder_csv_object.go#L31-L79⁠￼	Direkte Scalar-Inferenz kann YAML-Typsemantik verändern. Zellenzahl × Parserkosten messen.	Mittel
Context-Kopien in Apart-Schleifen	ChildContext kopiert Variable-Map und Variable-Listen auch bei Aufrufern, die nur MatchingNodes verwenden. context.go⁠￼	Variablenisolation und Referenzsemantik sind empfindlich. Allokationsprofil vor Änderung.	Mittel bis niedrig
unique und group_by(.) dispatchen SELF je Kind	Für den trivialen Self-Key wird je Kind ein voller Evaluator-/Context-Pfad ausgeführt. operator_unique.go⁠￼, operator_group_by.go⁠￼	Nur für exakt selfReferenceOpType direktes Kind verwenden.	Niedrig bis mittel
Kommentaroperator erzeugt Hilfsobjekte je Knoten	Regex, Buffer, bufio.Writer und YAML-Encoder werden je Match aufgebaut. operator_comments.go⁠￼	Lokaler Effekt; erst bei sehr vielen Kommentarknoten relevant.	Niedrig
Front-Matter-Datei wird nicht zuverlässig geschlossen	Split bewahrt einen *bufio.Reader; SafelyCloseReader schließt nur direkte *os.File. front_matter.go⁠￼, file_utils.go⁠￼	CLI öffnet höchstens eine Front-Matter-Datei; geringe praktische Schwere, aber in Library-Nutzung relevant.	Niedrig, zusammen mit FD-Ownership bereinigen

⸻

5. Skalierungs- und Messergebnisse

5.1 Baseline-nahe, repository-interne Messungen

Pfad	Workload	Ergebnis	Einschränkung
Top-Level-Eingabedateien	strace, mehrere Dateien	Dateien blieben bis Prozessende offen	genaue Umgebung im Ledger unvollständig
Split-Ausgabe	300 Ergebnisse, ulimit -n 128	too many open files	nicht unabhängig wiederholt
HCL-Kommentare	500 / 1.000 / 2.000 kommentierte Attribute	0,11 / 0,57 / 2,12 s	keine Wiederholungszahl, CPU- oder RSS-Angabe

Quelle: Baseline-Ledger.

5.2 Upstream-Vorher-/Nachher-Daten

Änderung	Vorher	Nachher	Aussagekraft
writeString, 51-Byte-String, ARM64	133,5 ns/op; 64 B; 1 alloc	26,4 ns/op; 0 B; 0 alloc	belastbarer lokaler Mikrobenchmark, kein E2E-Nachweis
Input-FD-Lifecycle, 50 Dateien	FD-Zahl stieg im Test von 6 auf 56	Test bleibt nach Cleanup stabil	direkte Ressourcenregression

5.3 Historische Nutzerberichte

Thema	Version / Eingabe	Messung	Einordnung
Farbausgabe	4.24.2, große YAML-Datei	36,762 s mit Farben; 0,382 s ohne	starker offener Befund; andere Version
Farbausgabe-Skalierung	1.091–4.157 Zeilen	1,759–93,44 s mit Farbe	extrem superlinear; Hardware nicht vollständig dokumentiert
TOML	4.52.2, 2.874 Zeilen	direkt 1,916 s; TOML→JSON→yq rund 0,35 s	Parserpfade nicht identisch; heutige Dependency neuer
Große YAML-Datei	4.16.2, 202 MB	>3:49 min; etwa 10 GB RAM	ältere YAML-Bibliothek; Architekturgrenze weiterhin vorhanden

5.4 Nicht gemessene Quellcode-Hypothesen

Nicht gemessen wurden insbesondere:

* Properties-Aufbau
* breite und tiefe XML-Strukturen
* JSON-Pfadkonstruktion bei deaktiviertem Debug
* Sort-Key-Caching
* doppelte Teilbaumkopien
* YAML-Tee-Buffer-Retention
* CSV-Zellparser
* HCL-Token pro Byte
* Interpolations-Parsercache
* Context-/Variablenkopien

Für belastbare Go-Messungen sollten go test -bench, -benchmem, -cpuprofile und -memprofile eingesetzt und Profile getrennt erhoben werden. Die offiziellen Go-Dokumentationen weisen darauf hin, dass CPU-, Heap- und andere Profile sich gegenseitig beeinflussen können und deshalb isoliert aufgenommen werden sollten. Abruf: 22. August 2026. 

Ein reproduzierbarer Standardlauf wäre:

go test ./pkg/yqlib \
  -run '^$' \
  -bench 'Benchmark(Color|HCLComments|TOML|Properties|XML|Sort|PickOmit)$' \
  -benchmem \
  -count 10 \
  -benchtime 2s \
  | tee baseline.txt
go test ./pkg/yqlib \
  -run '^$' \
  -bench 'Benchmark(Color|HCLComments|TOML|Properties|XML|Sort|PickOmit)$' \
  -benchmem \
  -count 10 \
  -benchtime 2s \
  | tee candidate.txt

Danach Vergleich mit benchstat, sofern verfügbar. CPU- und Heapprofile sollten für einzelne Benchmarks separat erzeugt werden.

⸻

6. Verworfene oder widerlegte Kandidaten

Per-Ergebnis-Kompilation der Dokumentseparator-Regex

PrintResults kompiliert eine konstante Regex innerhalb der Ergebnisschleife. Das ist unnötig, aber bislang ohne gemessene Relevanz. Der Baseline-Fork hat den Kandidaten selbst als Mikrooptimierung verworfen. Gegenüber Dateierzeugung, Encoding und Farbe ist ein materieller E2E-Effekt nicht belegt. Derzeit nicht verfolgen.

Pathologische String-Wiederholung

Ein früherer OOM-/Overflow-Pfad in repeatString wurde bereits vor der Baseline mit einer Größenbegrenzung abgesichert:

2ef934281ed9d0d6770847cba161aa5471d2fc19⁠￼

Für die Baseline kein neuer Fund.

Exponentielles Deep-Matching/Globbing

Ein historischer Worst Case wurde bereits 2021 korrigiert; der Commit dokumentierte eine Verbesserung von ungefähr 25,18 s auf 0,049 s:

dd259b495721c8be4d48ac487fa2eae047bc193b⁠￼

Bereits behoben.

„eval lädt immer alle Dateien gleichzeitig“

Das ist falsch. Das normale eval verarbeitet Dateien und YAML-Dokumente sequenziell. Richtig ist nur:

* Ein einzelnes Dokument wird vollständig materialisiert.
* eval-all hält alle Dokumente gleichzeitig.
* Ein großes Root-Array ist ein einzelnes Dokument und daher nicht elementweise gestreamt.

Allgemeine Debug-Logging-Kosten

Nicht jeder Debug-Aufruf ist teuer. Hilfen wie NodeToString können intern den Log-Level prüfen. Der belastbare Fund betrifft speziell Argumente wie GetNicePath(), die bereits vor dem Debugf-Aufruf ausgewertet werden.

HCL-Attributsortierung

sortedAttributes sortiert HCL-Attribute nach Source-Position, weil die HCL-API Attribute als Map bereitstellt und yq die Deklarationsreihenfolge erhalten will. O((N\log N)) ist hier nicht automatisch eine Fehloptimierung. Ein alternativer order-preserving Parserzugriff wäre nur nach semantischer Prüfung sinnvoll.

Historischer CLI-Startzeitvergleich

Issue #717⁠￼ berichtete für Version 4.5.0 ungefähr 11 Sekunden für 76 getrennte Aufrufe gegenüber ungefähr einer Sekunde bei v3. Der Issue ist von 2021 und belegt keine Startzeitregression der Baseline. Ohne aktuelle Prozess-Startmessung wird daraus kein heutiger Befund abgeleitet.

⸻

7. Abdeckungs- und Evidenzlücken

1. Keine unabhängige Ausführung: Der Baseline-Commit konnte in dieser Umgebung nicht gebaut und ausgeführt werden. Damit fehlen eigene CPU-, Heap-, RSS-, Syscall- und FD-Messungen.
2. Keine statistische Wiederholung: Die HCL- und Split-Daten im Fork-Ledger enthalten keine vollständigen Angaben zu Hardware, Go-Version, Wiederholungen und Streuung.
3. Keine integrierte Benchmark-Suite: Im geprüften Repository wurden keine BenchmarkXxx-Funktionen oder eingebauten pprof-Hilfen gefunden.
4. Fehlende aktuelle Großdateimessung: Die stärksten YAML-Speicherberichte stammen von älteren Versionen und Parserbibliotheken.
5. Fehlende reale Korpora: Benötigt werden repräsentative Kubernetes-/Helm-Dateien, uv.lock, Terraform/HCL, Spring Properties, breite und tiefe XML-Dateien sowie große CSV-Datensätze.
6. Diskussionen: Issues, PRs und Commits waren über die GitHub-Verbindung zugänglich. Eine repository-weite Volltextsuche aller GitHub Discussions stand über die verbundene Schnittstelle nicht zur Verfügung.
7. Suchabwesenheit ist kein Existenzbeweis: „Kein Duplikat gefunden“ bedeutet, dass die geprüften Issue-/PR-/Commit-Abfragen keine Treffer lieferten; versteckte, anders benannte oder nicht indexierte Diskussionen bleiben möglich.
8. Plattformabdeckung: Windows-spezifische Handle- und Rename-Semantik sowie macOS wurden nicht ausgeführt.
9. Library-Langzeitbetrieb: Die CLI beendet sich meist nach einem Lauf. FD- und Retention-Probleme können in eingebetteter Library-Nutzung deutlich stärker wirken und benötigen Langzeittests.
10. Semantische Referenztests: Für Kopier-, Index- und Streamingänderungen fehlen systematische Paritätstests für Kommentare, Tags, Styles, Aliase, Anchors, doppelte Keys und Fehlerzeitpunkte.

⸻

8. Umsetzungsreihenfolge

8.1 Sofort umsetzbare, stark belegte Korrekturen

1. Fork auf den aktuellen Upstream rebasen oder mindestens die beiden gemergten Fixes backporten:
    * Input-FD-Fix: cb7b7074⁠￼
    * io.WriteString: 5c302ee3⁠￼
2. Split-Ausgabe schließen: Writer-/Closer-Ownership explizit modellieren und mit niedrigem FD-Limit sowie deaktivierter GC testen.
3. loadWithDecoder schließen: defer safelyCloseFile(file) unmittelbar nach erfolgreichem Open; Regressionstest mit 50–100 Loader-Aufrufen.
4. Im selben Lifecycle-Paket Front-Matter-Ownership bereinigen: Der Original-*os.File sollte explizit vom Handler gehalten und in CleanUp geschlossen werden.

8.2 Kandidaten, die zuerst fokussiert gemessen werden müssen

1. Farbausgabe: höchste erwartete CPU- und Latenzwirkung.
2. TOML und Properties: quadratischer Builderpfad mit realistischen großen Eingaben.
3. HCL-Kommentare: quellcodebelegte Vollscans und vorhandene superlineare Messreihe.
4. XML breit/tief: zwei getrennte Skalierungsreihen.
5. JSON-Pfadlogging: sehr kleiner, risikoarmer Patch; nur End-to-End-Anteil bestätigen.
6. Sort-Key-Caching: insbesondere numerische und Timestamp-Daten.
7. Doppelte Kopien in pick, omit und collect_object.

8.3 Langfristige Architekturthemen

1. Eingeschränkter Streamingmodus für streambare Root-Array- und Dokumentoperationen.
2. Gemeinsamer order-preserving Decoder-Builder mit lokaler Key-Indizierung und explizitem Child-Adoption-Pfad.
3. Streamingfähige beziehungsweise encoderintegrierte Farbausgabe.
4. Immutables oder klonbares Expression-IR, um Interpolationssegmente und andere stabile Ausdrücke wiederzuverwenden.
5. Performance-CI: feste Skalierungsbenchmarks für Zeit, B/op, allocs/op, Peak-RSS und FD-Zahl.

8.4 Derzeit nicht verfolgen

* Dokumentseparator-Regex
* allgemeines Pooling kleiner Buffer ohne Profilnachweis
* breite globale Map-Indizes ohne geklärte Key-Semantik
* Parallelisierung des allgemeinen Evaluators
* Änderungen an container/list allein
* pauschales Entfernen von Parent-/Key-Zeigern
* reine Stringbuilder-/Formatierungsänderungen außerhalb gemessener Hot Paths

Empfehlung: Die Baseline sollte nicht unverändert weiterentwickelt werden. Zuerst sind die bereits gemergten Upstream-Fixes für normale Eingabedateien und writeString zu übernehmen. Unmittelbar danach sollten die zwei weiterhin offenen, quellcodebelegten Ressourcenfehler behoben werden: fehlendes Schließen von Split-Ausgabedateien und fehlendes Schließen in loadWithDecoder. Diese Änderungen besitzen den höchsten Nutzen, die stärkste Evidenz und ein begrenztes semantisches Risiko. Als nächstes Performance-Projekt ist die Farbausgabe zu behandeln; sie ist der stärkste noch offene CPU-/Latenzbefund mit vorhandenen realen Messungen. Parallel sollte eine kleine Skalierungs-Benchmark-Suite für TOML, Properties, HCL und XML eingerichtet werden, bevor deren Builder- und Encoderpfade umgebaut werden.

Nächster Schritt: Ich würde als Erstes zwei GC-unabhängige FD-Regressionstests am exakten Baseline-Commit anlegen: einen für 300 Split-Ergebnisse unter niedrigem RLIMIT_NOFILE und einen für 100 Aufrufe von .[] | load(.). Danach würde ich die Ownership-Grenzen in printer_writer.go und operator_load.go korrigieren und dieselben Tests gegen Baseline, Patch und aktuellen Upstream ausführen. Dieser Schritt liefert zugleich einen unmittelbar nutzbaren Fix, bestätigt die beiden kritischsten noch offenen Befunde reproduzierbar und schafft das Testmuster für weitere Ressourcen-Lifecycle-Probleme.

## 9. Abgleich und aktueller Status

Dieser Bericht bleibt die historische Analyse der Baseline `f6f75daf`.
Der Fork steht inzwischen auf `3d42f04` und enthält die dokumentarische Ledger-Migration.
Die Quelländerungen dieser Untersuchung waren am Ausgangspunkt noch nicht in `HEAD` enthalten.

Die drei getrennten Datei-Ownership-Befunde und der Front-Matter-Befund wurden umgesetzt.

- Eingabedateien erhalten einen expliziten Cleanup-Callback für Stream- und All-at-once-Auswertung.
- Split-Ausgaben besitzen einen internen Close-Pfad nach Flush.
- Split-Ausgaben melden Appendix-Nutzung ohne Resultat als Fehler.
- `loadWithDecoder` schließt die lokal geöffnete Datei auch bei Decoderfehlern.
- Front Matter besitzt die Originaldatei und temporäre Datei bis zum zentralen Cleanup.
- `--front-matter=process` mit `--split-exp` wird als nicht unterstützte Kombination abgelehnt.
- `writeString` nutzt `io.WriteString`, und die deaktivierte Pfadprotokollierung baut keinen Pfad mehr vorab.

Für Eingabe-, Split-, Loader- und Front-Matter-Lifecycle existieren GC-unabhängige FD-Regressionen.
Die fokussierte Benchmark-Suite misst Farbe, HCL-Kommentare, TOML, Properties, XML, Node-Kopien sowie Pick/Omit.
Die gemessenen TOML-, Properties-, XML- und Farbpfade sind jetzt als ISSUE-021 bis ISSUE-024 ledgerisiert.
Die erste Messung bestätigt hohe isolierte Kosten bei HCL-Kommentaren, TOML und Properties.
Diese Messung beweist noch keinen End-to-end-Gewinn und rechtfertigt deshalb keine riskante Decoder-Neuschreibung.

Die übrigen Kandidaten bleiben nach Evidenz getrennt.

- HCL-Kommentare, Node-Kopien und Pick/Omit besitzen Messpunkte, benötigen aber noch Paritäts- und Größenreihen.
- Sortierung, SELF-Auswertung, YAML-Retention, Interpolation, Regex und Context-Kopien bleiben ungeklärt.
- CSV-Materialisierung, große Einzeldokumente und globale Indexierung sind Architekturthemen ohne neuen Ledger-Eintrag.
- Der ehemalige Dokumentseparator-Mikrokandidat bleibt archiviert, weil kein materieller End-to-end-Effekt belegt ist.

Es wurden keine externen Issues, Pull Requests oder Kommentare veröffentlicht.
Vor einer Veröffentlichung sind exakter Entwurf, Ziel und die vorgeschriebene Agentenoffenlegung separat zu genehmigen.
Als nächster Abschluss gelten fokussierte Tests, Repository-Qualitätsgates, Fork-Commit und ein sauberer Upstream-Diff.
