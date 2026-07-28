package com.example.exp001.positive;

import android.app.Activity;
import android.os.Bundle;
import android.provider.Settings;

import java.io.IOException;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

/**
 * EXP-001 positive fixture.
 *
 * This deliberately propagates ANDROID_ID through an application helper method
 * into an HTTP request body. The reserved .invalid domain prevents resolution to
 * a real service. This fixture is for authorized static-analysis testing only.
 */
public final class MainActivity extends Activity {
    private static final String TEST_ENDPOINT =
            "https://collector.invalid/upload";

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        String deviceIdentifier = readDeviceIdentifier();
        forwardToNetwork(deviceIdentifier);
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
