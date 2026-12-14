# ✨ Planet Visibility & Heliacal Events · VedAstro Ephemeris

![Jupiter's altitude and magnitude compared with the sky magnitude limit](./docs/example.png)

Check if a planet is above the horizon or bright enough to see. Estimate morning and evening appearances.

**[Try the API builder ↗](https://vedastro.org/Swiss-Ephemeris-Heliacal-Rising-Planet-Visibility-Free-API-Builder.html)** · [Pick a scenario](#-pick-a-scenario) · [Run an example](#-run-an-example) · [Read a result](#-read-a-result)

## When does a planet emerge from the solar glare?

A heliacal rising is a body’s first visible appearance in the morning sky after a period hidden in sunlight. A planet can already be above the horizon while twilight still overwhelms it. A visibility calculation estimates whether its brightness clears the modeled detection threshold. [Swiss Ephemeris heliacal event and visibility model](https://www.astro.com/swisseph/swephprg.htm#heliacal-risings-etc.-swe_heliacal_ut).

### Choosing a morning to observe

For a supported planet, search for the next heliacal rising at your site. To investigate a particular morning, evaluate the limiting magnitude at the intended observing time and compare it with the planet’s magnitude. The prediction depends on observing conditions, so use it as a planning estimate.

For a production integration, see [API pricing and key purchase options](https://vedastro.org/Developer-API-Pricing.html).

## 🚀 Run an example

Clone this repo, then run either set of commands from its root. The examples use the official SDKs and work on the public free tier. Pick any scenario name from the list below.

**Python 3.10+** · Activate a virtual environment before installing.

```sh
python -m pip install -r requirements.txt
python run.py jupiter-at-midnight
```

**Node.js 22+**

```sh
npm ci
node run.cjs jupiter-at-midnight
```

The same scenarios also run in [Java, Go, Dart, and PHP](#-more-sdks).

## 🎯 Pick a scenario

1. **Could I see Jupiter from this location at midnight?**
   Run `jupiter-at-midnight`. Check aboveHorizon first. When above the horizon, inspect visible and the magnitude limit.

2. **Does waiting two hours change the result?**
   Run `jupiter-later`. Compare aboveHorizon with the midnight run. When Jupiter is below the horizon, the response omits altitude and visibility.

3. **When is the next morning appearance of Venus at this site?**
   Run `venus-morning-return`. Read event for the predicted date and any visibility details returned.

4. **Was Jupiter higher before midnight at this site?**
   Run `jupiter-an-hour-earlier`. Compare altitude with the midnight estimate if Jupiter is above the horizon.

5. **When did Venus first become visible in the evening after the chosen date?**
   Run `venus-evening-return`. Read the predicted event time for this location.

Edit the inputs and output fields in [scenarios.json](./scenarios.json) to make a scenario your own. A trailing `Z` in a timestamp means UTC.

## 📊 Read a result

**Could I see Jupiter from this location at midnight?**

Check aboveHorizon first. When above the horizon, inspect visible and the magnitude limit. Here is a shortened result from the live API. Decimals are rounded for readability.

```json
{
  "object": "Jupiter",
  "aboveHorizon": true,
  "altitudeDegrees": 13.72929764,
  "visualMagnitude": -2.54511945,
  "limitingMagnitude": 5.73938676,
  "visible": true
}
```

<details>
<summary>See the inputs for this request</summary>

The SDK calls `EphemerisVisibility` with these inputs.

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

</details>

## 🧰 More SDKs

<details>
<summary>Java</summary>

Use JDK 21 and Git. Set `JAVA_HOME` to your JDK. On Windows, enter `.sdk-java`, run `.\mvnw.cmd -DskipTests package`, then return to the example directory for the `java` command.

```sh
git clone https://github.com/VedAstro/VedAstro.Java.git .sdk-java
git -C .sdk-java checkout --detach ecc37ecdf4f4ecfe9f05a39e83f929fea062ca5d
(cd .sdk-java && ./mvnw -DskipTests package)
java --class-path .sdk-java/target/vedastro-1.0.0.jar Run.java jupiter-at-midnight
```

</details>

<details>
<summary>Go</summary>

Use Go 1.26 or later.

```sh
go mod download
go run . jupiter-at-midnight
```

</details>

<details>
<summary>Dart</summary>

Use Dart 3 and Git.

```sh
dart pub get
dart run run.dart jupiter-at-midnight
```

</details>

<details>
<summary>PHP</summary>

Use PHP 8.1 or later with the OpenSSL extension enabled and Git.

```sh
git clone https://github.com/VedAstro/VedAstro.PHP.git .sdk-php
git -C .sdk-php checkout --detach 03a0ae047fdf0038aae6c9b1385970cabccc7ee1
php run.php jupiter-at-midnight
```

</details>

If you hit the free-tier limit while trying several examples, wait a minute and run the next one.

[Browse all Ephemeris repos from the Python index](https://github.com/VedAstro/VedAstro.Ephemeris.Python) · [Node.js index](https://github.com/VedAstro/VedAstro.Ephemeris.NodeJS) · [MIT license](./LICENSE)
