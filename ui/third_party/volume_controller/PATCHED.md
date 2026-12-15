Vendored copy of volume_controller 3.7.1 (MIT, kurenai7968) with a Linux-only change (card uialsa):
`linux/audio_controller.cc`, `linux/include/volume_controller/audio_controller.h`,
`linux/volume_controller_plugin.cc`: opening the ALSA mixer no longer throws a C++ exception, because
the Flutter Linux engine's unwinder cannot catch exceptions thrown in plugin libraries (std::terminate).
Everything else, and the Dart, macOS, iOS, Android and Windows code, is the pub.dev 3.7.1 original
(`example/` and `test/` removed). Drop this copy when upstream stops throwing at open.
