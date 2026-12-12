# VedAstro Ephemeris · Limiting Magnitude & Heliacal Events

Estimate whether a planet is visible under local sky conditions or find its next heliacal appearance. Each example uses an official VedAstro SDK and runs on the public API free tier.

[Open the API builder](https://vedastro.org/Swiss-Ephemeris-Heliacal-Rising-Planet-Visibility-Free-API-Builder.html) · [Python index](https://github.com/VedAstro/VedAstro.Ephemeris.Python) · [Node.js index](https://github.com/VedAstro/VedAstro.Ephemeris.NodeJS)

## Pick a scenario

| Scenario | What it answers | What to read |
| --- | --- | --- |
| `jupiter-at-midnight` | Could I see Jupiter from this location at midnight? | Check aboveHorizon first. When above the horizon, inspect visible and the magnitude limit. |
| `jupiter-later` | Does waiting two hours change the result? | Compare aboveHorizon with the midnight run. When Jupiter is below the horizon, the response omits altitude and visibility. |
| `venus-morning-return` | When is the next morning appearance of Venus at this site? | Read event for the predicted date and any visibility details returned. |

For the first scenario, the SDK calls `EphemerisVisibility` with the following parameters. Edit [scenarios.json](scenarios.json) to try your own inputs. Times with a trailing `Z` are in UTC.

```json
{
  "time": "2000-01-01T00:00:00Z",
  "objectName": "Jupiter",
  "latitude": 0,
  "longitude": 0,
  "operation": "Limit",
  "eventType": "MorningFirst"
}
```

## Run it with an SDK

Run the commands from this repository. Replace `jupiter-at-midnight` with any scenario name from the table. The scripts print the relevant fields from the response.

### Python

Use Python 3.10 or later. Activate a virtual environment before installing.

```sh
python -m pip install -r requirements.txt
python run.py jupiter-at-midnight
```

### Node.js

Use Node.js 22 or later.

```sh
npm ci
node run.cjs jupiter-at-midnight
```

### Java

Use JDK 21 and Git. Set `JAVA_HOME` to your JDK. On Windows, enter `.sdk-java`, run `.\mvnw.cmd -DskipTests package`, then return to the example directory for the `java` command.

```sh
git clone https://github.com/VedAstro/VedAstro.Java.git .sdk-java
git -C .sdk-java checkout --detach ecc37ecdf4f4ecfe9f05a39e83f929fea062ca5d
(cd .sdk-java && ./mvnw -DskipTests package)
java --class-path .sdk-java/target/vedastro-1.0.0.jar Run.java jupiter-at-midnight
```

### Go

Use Go 1.26 or later.

```sh
go mod download
go run . jupiter-at-midnight
```

### Dart

Use Dart 3 and Git.

```sh
dart pub get
dart run run.dart jupiter-at-midnight
```

### PHP

Use PHP 8.1 or later with the OpenSSL extension enabled and Git.

```sh
git clone https://github.com/VedAstro/VedAstro.PHP.git .sdk-php
git -C .sdk-php checkout --detach 03a0ae047fdf0038aae6c9b1385970cabccc7ee1
php run.php jupiter-at-midnight
```

When running many scenarios on the free tier, pause if the API reports HTTP 429.
