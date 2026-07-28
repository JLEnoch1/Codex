# EXP-001 team-owned fixtures

This local repository contains two source-controlled Android fixtures created
solely for authorized EXP-001 static-analysis testing.

- `positive`: reads `Settings.Secure.ANDROID_ID` and propagates the value
  through application methods into an `HttpURLConnection` request body.
- `negative`: reads the same identifier, but sends only the constant
  `healthcheck`.
- Both use `https://collector.invalid/upload`; `.invalid` is a reserved domain
  and no real service is targeted.
- Neither APK contains third-party application code, production credentials, or
  a production endpoint.

Build and signing are performed by `../build/build-fixtures.sh`. The script
uses Android SDK Build Tools 36.1.0, Android platform 36.1, JDK 11, D8, and a
dedicated non-production EXP-001 signing key.
