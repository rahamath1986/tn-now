package com.tnnow.mobile

import android.accounts.AccountManager
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private val channelName = "in.tn24.app/device_accounts"
    private val pickAccountRequestCode = 4024
    private var pendingAccountResult: MethodChannel.Result? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)

        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, channelName)
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "getDeviceEmails" -> {
                        try {
                            val manager = AccountManager.get(this)
                            val emails = manager.accounts
                                .mapNotNull { it.name?.trim() }
                                .filter { it.contains("@") }
                                .distinct()
                            result.success(emails)
                        } catch (_: Exception) {
                            result.success(emptyList<String>())
                        }
                    }

                    "pickDeviceAccount" -> {
                        if (pendingAccountResult != null) {
                            result.error("IN_PROGRESS", "Account picker already open", null)
                            return@setMethodCallHandler
                        }
                        try {
                            // Passing null for allowableAccountTypes lists ALL email accounts
                            // configured on the Android device (Google, Exchange, IMAP, etc.)
                            val intent = AccountManager.newChooseAccountIntent(
                                null,
                                null,
                                null,
                                null,
                                null,
                                null,
                                null,
                            )
                            pendingAccountResult = result
                            @Suppress("DEPRECATION")
                            startActivityForResult(intent, pickAccountRequestCode)
                        } catch (_: ActivityNotFoundException) {
                            pendingAccountResult = null
                            result.success(null)
                        } catch (e: Exception) {
                            pendingAccountResult = null
                            result.error("PICK_FAILED", e.message, null)
                        }
                    }

                    else -> result.notImplemented()
                }
            }
    }

    @Suppress("DEPRECATION")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == pickAccountRequestCode) {
            val callback = pendingAccountResult
            pendingAccountResult = null
            if (resultCode == Activity.RESULT_OK && data != null) {
                val accountName = data.getStringExtra(AccountManager.KEY_ACCOUNT_NAME)
                callback?.success(accountName)
            } else {
                callback?.success(null)
            }
        }
    }
}
