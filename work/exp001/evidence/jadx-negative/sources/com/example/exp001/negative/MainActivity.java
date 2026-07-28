            package com.example.exp001.negative;

            import android.app.Activity;
            import android.os.Bundle;
            import android.provider.Settings;
            import java.io.IOException;
            import java.io.OutputStream;
            import java.net.HttpURLConnection;
            import java.net.URL;
            import java.nio.charset.StandardCharsets;
            
            /* JADX INFO: loaded from: classes.dex */
            public final class MainActivity extends Activity {
                private static final String TEST_ENDPOINT = "https://collector.invalid/upload";
                private String observedDeviceIdentifier;

/* 19 */        public MainActivity() {            
                }

                @Override // android.app.Activity
/* 26 */        protected void onCreate(Bundle r1) {            
/* 27 */            super.onCreate(r1);
/* 28 */            this.observedDeviceIdentifier = readDeviceIdentifier();
/* 29 */            forwardToNetwork("healthcheck");
                }

/* 32 */        private String readDeviceIdentifier() {            
/* 33 */            return Settings.Secure.getString(getContentResolver(), "android_id");
                }

/* 38 */        private void forwardToNetwork(String r1) {            
/* 39 */            transmit(r1);
                }

/* 42 */        private void transmit(String r4) {            
/* 45 */            HttpURLConnection r0 = null;
/* 46 */            HttpURLConnection r1 = (HttpURLConnection) new URL(TEST_ENDPOINT).openConnection();     // Catch: Throwable -> L11 IOException -> L15
                    goto L16
                L21:
/* 47 */            r1.setRequestMethod("POST");     // Catch: Throwable -> L7 IOException -> L9
/* 48 */            r1.setDoOutput(true);     // Catch: Throwable -> L7 IOException -> L9
/* 49 */            byte[] r42 = r4.getBytes(StandardCharsets.UTF_8);     // Catch: Throwable -> L7 IOException -> L9
/* 50 */            OutputStream r02 = r1.getOutputStream();     // Catch: Throwable -> L7 IOException -> L9
/* 51 */            r02.write(r42);     // Catch: Throwable -> L7 IOException -> L9
/* 52 */            r02.close();     // Catch: Throwable -> L7 IOException -> L9
/* 56 */            if (r1 == null) goto L23;
/* 57 */            r1.disconnect();
/* 60 */            return;
                L23:
/* 60 */            return;
                L7:
/* 56 */            th = th;
                    r0 = r1;
                L12:
                    if (r0 == null) goto L14;
/* 57 */            r0.disconnect();
                L14:
/* 59 */            throw th;
                L10:
                    r0 = r1;
                L11:
/* 56 */            th = th;
                L16:
/* 56 */            if (r0 == null) goto L25;
/* 57 */            r0.disconnect();
/* 60 */            return;
                }
            }
