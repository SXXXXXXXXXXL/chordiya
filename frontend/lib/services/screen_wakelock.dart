import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

/// Safe screen-wakelock wrapper for hands-free guitar sessions.
///
/// Short-circuits in headless `flutter test` environments and catches
/// [MissingPluginException] / [PlatformException] so widget tests and
/// unsupported targets become silent no-ops.
class ScreenWakelock {
  ScreenWakelock._();

  static bool _isHeadlessTestEnvironment() {
    if (!kIsWeb && Platform.environment.containsKey('FLUTTER_TEST')) {
      return true;
    }
    try {
      final String bindingName = WidgetsBinding.instance.runtimeType.toString();
      if (bindingName.contains('TestWidgetsFlutterBinding')) {
        return true;
      }
    } catch (_) {
      return true;
    }
    return false;
  }

  /// Keeps the screen awake during active Auto-Scroll or Smooth Switch drills.
  static Future<void> enable() async {
    if (_isHeadlessTestEnvironment()) {
      return;
    }
    try {
      await WakelockPlus.enable();
    } on MissingPluginException {
      // Headless widget tests safely skip platform wakelock calls.
    } on PlatformException {
      // Ignore platform wakelock errors without disrupting guitar practice.
    } on UnimplementedError {
      // Ignore unimplemented platform stubs.
    }
  }

  /// Releases the screen wakelock when playback stops or screen disposes.
  static Future<void> disable() async {
    if (_isHeadlessTestEnvironment()) {
      return;
    }
    try {
      await WakelockPlus.disable();
    } on MissingPluginException {
      // Headless widget tests safely skip platform wakelock calls.
    } on PlatformException {
      // Ignore platform wakelock errors without disrupting guitar practice.
    } on UnimplementedError {
      // Ignore unimplemented platform stubs.
    }
  }
}
