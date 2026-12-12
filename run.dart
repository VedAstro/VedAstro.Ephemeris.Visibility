// Run one scenario with the VedAstro Dart SDK.
import 'dart:convert';
import 'dart:io';
import 'package:vedastro/vedastro.dart';

Future<void> main(List<String> args) async {
  final config = jsonDecode(await File('scenarios.json').readAsString())
      as Map<String, dynamic>;
  final scenarios = config['scenarios'] as Map<String, dynamic>;
  if (args.length != 1 || !scenarios.containsKey(args.single)) {
    throw ArgumentError('Choose a scenario: ${scenarios.keys.join(', ')}');
  }

  final sample = scenarios[args.single] as Map<String, dynamic>;
  final client = VedAstroClient(silent: true, timeout: Duration(seconds: 30));
  final result = await client.call(
    config['method'] as String,
    parameters: sample['parameters'] as Map<String, dynamic>,
  ) as Map;
  final excerpt = {
    for (final field in sample['show'] as List)
      if (result.containsKey(field)) field: result[field],
  };
  stdout.writeln(const JsonEncoder.withIndent('  ').convert(excerpt));
}
