package com.example.exp001.negative;

import android.app.Activity;
import android.os.Bundle;
import android.provider.Settings;

import java.io.IOException;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

/**
 * EXP-001 negative fixture.
 *
 * This reads ANDROID_ID and performs the same network operation as the positive
 * fixture, but sends only a fixed non-sensitive constant. It must not produce the
 * target Source-to-Sink finding.
 */
public final class MainActivity extends Activity {
    private static final String TEST_ENDPOINT =
            "https://collector.invalid/upload";
    private String observedDeviceIdentifier;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        observedDeviceIdentifier = readDeviceIdentifier();
        forwardToNetwork("healthcheck");
    }

    private String readDeviceIdentifier() {
        return Settings.Secure.getString(
                getContentResolver(),
                Settings.Secure.ANDROID_ID);
    }

    private void forwardToNetwork(String value) {
        transmit(value);
    }

    private void transmit(String value) {
        HttpURLConnection connection = null;
        try {
            URL endpoint = new URL(TEST_ENDPOINT);
            connection = (HttpURLConnection) endpoint.openConnection();
            connection.setRequestMethod("POST");
            connection.setDoOutput(true);
            byte[] body = value.getBytes(StandardCharsets.UTF_8);
            OutputStream stream = connection.getOutputStream();
            stream.write(body);
            stream.close();
        } catch (IOException ignored) {
            // Network success is intentionally irrelevant to this static fixture.
        } finally {
            if (connection != null) {
                connection.disconnect();
            }
        }
    }
}
