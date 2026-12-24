import 'dart:async';
import 'dart:math';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:speech_to_text/speech_recognition_error.dart';
import 'package:speech_to_text/speech_to_text.dart';

import '../../ui/controls.dart';
import '../../ui/marks.dart';
import '../../ui/motion.dart';
import '../../ui/parts.dart';
import '../../ui/tokens.dart';

/// Writes down what is said, on the phone itself. Gives back the text once the person keeps it.
Future<String?> speak(BuildContext context, {required String keep}) {
  FocusScope.of(context).unfocus();
  return showModalBottomSheet<String>(
    context: context,
    useRootNavigator: true,
    isScrollControlled: true,
    useSafeArea: true,
    isDismissible: false,
    enableDrag: false,
    backgroundColor: context.c.raised,
    barrierColor: context.c.scrim,
    elevation: 0,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(Radii.sheet)),
    ),
    builder: (_) => _SpeakSheet(keep: keep),
  );
}

/// One recogniser for the whole app: the plugin takes its callbacks only once.
final _ear = SpeechToText();
void Function(String)? _onStatus;
void Function(SpeechRecognitionError)? _onError;

class _SpeakSheet extends StatefulWidget {
  const _SpeakSheet({required this.keep});

  final String keep;

  @override
  State<_SpeakSheet> createState() => _SpeakSheetState();
}

enum _Mode { starting, listening, stopped, closed, silent }

class _SpeakSheetState extends State<_SpeakSheet> with WidgetsBindingObserver {
  final _text = TextEditingController(), _watch = Stopwatch();
  final _levels = List.filled(34, 0.0, growable: true);
  var _mode = _Mode.starting;

  /// What the current stretch adds to [_done].
  String _done = '', _now = '';
  double _low = 0, _high = 1;
  Timer? _second;
  bool _again = false;

  bool get _typing => _mode == _Mode.stopped || _mode == _Mode.closed || _mode == _Mode.silent;
  String get _heard => [_done, _now].where((s) => s.isNotEmpty).join(_gap);

  /// Chinese and Japanese go on without a space.
  String get _gap =>
      RegExp(r'[\u3000-\u30ff\u3400-\u9fff\uff00-\uffef]$').hasMatch(_done) ? '' : ' ';

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _onStatus = _status;
    _onError = _error;
    _begin();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _onStatus = null;
    _onError = null;
    _second?.cancel();
    unawaited(_ear.cancel());
    _text.dispose();
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.paused && _mode == _Mode.listening) _stop();
  }

  Future<void> _begin() async {
    var ready = false;
    try {
      ready = await _ear.initialize(
        onStatus: (s) => _onStatus?.call(s),
        onError: (e) => _onError?.call(e),
      );
    } on PlatformException {
      // No recogniser on this phone.
    }
    if (!mounted) return;
    if (!ready) {
      final allowed = await _ear.hasPermission;
      if (mounted) setState(() => _mode = allowed ? _Mode.silent : _Mode.closed);
      return;
    }
    _done = _text.text.trim();
    _now = '';
    setState(() => _mode = _Mode.listening);
    _watch.start();
    _second ??= Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() {});
    });
    await _listen();
  }

  Future<void> _listen() async {
    if (_mode != _Mode.listening || !mounted) return;
    _again = false;
    try {
      await _ear.listen(
        onResult: (r) {
          if (mounted && _mode == _Mode.listening) setState(() => _now = r.recognizedWords.trim());
        },
        onSoundLevelChange: _level,
        listenOptions: SpeechListenOptions(
          onDevice: true,
          listenMode: ListenMode.dictation,
          cancelOnError: true,
          autoPunctuation: true,
          listenFor: const Duration(minutes: 5),
          pauseFor: const Duration(seconds: 20),
        ),
      );
    } on Object {
      _give();
    }
  }

  void _level(double level) {
    if (!mounted || _mode != _Mode.listening) return;
    _low = min(_low, level);
    _high = max(_high, level);
    setState(() {
      _levels
        ..removeAt(0)
        ..add(((level - _low) / (_high - _low)).clamp(0, 1));
    });
  }

  /// The system stops after every pause; the person has not, so it goes on.
  void _status(String status) {
    if (status != SpeechToText.doneStatus || _mode != _Mode.listening) return;
    _goOn();
  }

  void _goOn() {
    if (_again || !mounted) return;
    _again = true;
    _done = _heard;
    _now = '';
    Timer(const Duration(milliseconds: 150), _listen);
  }

  void _error(SpeechRecognitionError e) {
    if (_mode != _Mode.listening || !mounted) return;
    if (const {
      'error_no_match',
      'error_speech_timeout',
      'error_busy',
      'error_client',
    }.contains(e.errorMsg)) {
      _goOn();
    } else if (e.errorMsg == 'error_permission') {
      _rest(_Mode.closed);
    } else {
      _give();
    }
  }

  void _give() => _rest(_heard.isEmpty ? _Mode.silent : _Mode.stopped);

  void _rest(_Mode mode) {
    if (!mounted) return;
    _watch.stop();
    _text.text = _heard;
    setState(() => _mode = mode);
  }

  void _stop() {
    HapticFeedback.lightImpact();
    unawaited(_ear.stop());
    _rest(_Mode.stopped);
  }

  void _keep() {
    final text = (_typing ? _text.text : _heard).trim();
    if (text.isEmpty) return;
    unawaited(_ear.stop());
    Navigator.of(context).pop(text);
  }

  Future<void> _discard() async {
    if (_mode == _Mode.listening) _stop();
    final t = context.t;
    if (_text.text.trim().isEmpty ||
        await confirm(context, title: t.discardTitle, text: t.discardText, yes: t.discard)) {
      if (mounted) Navigator.of(context).pop();
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.c, t = context.t, on = _mode == _Mode.listening;
    final media = MediaQuery.of(context), empty = (_typing ? _text.text : _heard).trim().isEmpty;
    final note = switch (_mode) {
      _Mode.closed => t.micClosed,
      _Mode.silent => t.noRecogniser,
      _ => t.speakPrivacy,
    };
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (done, _) {
        if (!done) _discard();
      },
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          20,
          20,
          20,
          max(media.viewInsets.bottom, media.padding.bottom) + 16,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: risen([
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              spacing: 8,
              children: [
                if (on)
                  Ripple(
                    color: c.bad,
                    child: Container(
                      width: 10,
                      height: 10,
                      decoration: BoxDecoration(shape: BoxShape.circle, color: c.bad),
                    ),
                  ),
                Text(
                  _mode == _Mode.closed || _mode == _Mode.silent
                      ? t.typeInstead
                      : '${_watch.elapsed.inMinutes}:${'${_watch.elapsed.inSeconds % 60}'.padLeft(2, '0')}',
                  style: Ty.subS.on(c.ink2),
                ),
              ],
            ),
            const SizedBox(height: 18),
            ConstrainedBox(
              constraints: BoxConstraints(minHeight: 96, maxHeight: media.size.height * .34),
              child: _typing
                  ? TextField(
                      controller: _text,
                      autofocus: _mode != _Mode.stopped,
                      maxLines: null,
                      textAlign: TextAlign.center,
                      textCapitalization: TextCapitalization.sentences,
                      keyboardType: TextInputType.multiline,
                      onChanged: (_) => setState(() {}),
                      style: Ty.title.on(c.ink),
                      decoration: InputDecoration.collapsed(
                        hintText: t.onYourMind,
                        hintStyle: Ty.title.on(c.ink3),
                      ),
                    )
                  : SingleChildScrollView(
                      reverse: true,
                      child: Semantics(
                        liveRegion: true,
                        child: Text(
                          _heard.isEmpty ? t.saySomething : _heard,
                          textAlign: TextAlign.center,
                          style: Ty.title.on(_heard.isEmpty ? c.ink3 : c.ink),
                        ),
                      ),
                    ),
            ),
            const SizedBox(height: 18),
            Reveal(
              child: _mode == _Mode.closed || _mode == _Mode.silent
                  ? null
                  : Row(
                      spacing: 16,
                      children: [
                        Expanded(
                          child: SizedBox(
                            height: 56,
                            child: CustomPaint(
                              painter: _Wave(_levels, on ? c.brand : c.line, on ? c.trail : c.line),
                            ),
                          ),
                        ),
                        Press(
                          label: on ? t.stop : t.goOnSpeaking,
                          onTap: _mode == _Mode.starting ? null : (on ? _stop : _begin),
                          child: Stack(
                            alignment: Alignment.center,
                            children: [
                              // The key hears: its ring swells with the voice.
                              AnimatedScale(
                                scale: on && !context.calm ? 1 + .3 * _levels.last : 1,
                                duration: const Duration(milliseconds: 140),
                                child: Container(
                                  width: 56,
                                  height: 56,
                                  decoration: BoxDecoration(
                                    shape: BoxShape.circle,
                                    color: on ? c.badSoft : c.soft,
                                  ),
                                ),
                              ),
                              Swap(
                                from: .4,
                                child: PmIcon(
                                  on ? 'square' : 'mic',
                                  key: ValueKey(on),
                                  size: 22,
                                  color: on ? c.bad : c.brandText,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
            ),
            const SizedBox(height: 16),
            Text(note, textAlign: TextAlign.center, style: Ty.sub.on(c.ink3)),
            const SizedBox(height: 16),
            Row(
              spacing: 10,
              children: [
                Expanded(
                  child: BigButton(t.discard, kind: Kind.plain, onTap: _discard),
                ),
                Expanded(child: BigButton(widget.keep, onTap: empty ? null : _keep)),
              ],
            ),
          ]),
        ),
      ),
    );
  }
}

class _Wave extends CustomPainter {
  _Wave(List<double> levels, this.color, this.end) : levels = [...levels];

  final List<double> levels;
  final Color color, end;

  @override
  void paint(Canvas canvas, Size size) {
    final step = size.width / levels.length;
    for (final (i, level) in levels.indexed) {
      final tall = 4 + (size.height - 4) * level;
      canvas.drawRRect(
        RRect.fromRectAndRadius(
          Rect.fromCenter(
            center: Offset(step * (i + .5), size.height / 2),
            width: min(5, step * .6),
            height: tall,
          ),
          const Radius.circular(3),
        ),
        Paint()..color = Color.lerp(color, end, i / levels.length)!,
      );
    }
  }

  @override
  bool shouldRepaint(_Wave old) => true;
}
