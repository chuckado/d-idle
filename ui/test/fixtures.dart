import 'dart:convert';
import 'dart:io';

/// Frozen replies of the bot's fixture viewer (go run ./tools/uishots serve), copied byte for byte (V: curl of the four routes).
Map<String, dynamic> fixture(String name) =>
    jsonDecode(File('test/fixtures/$name.json').readAsStringSync())
        as Map<String, dynamic>;
