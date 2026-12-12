// Run one scenario with the VedAstro Java SDK.
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.LinkedHashMap;
import java.util.List;
import org.vedastro.Json;
import org.vedastro.VedAstroClient;

class Run {
    public static void main(String[] args) throws Exception {
        var config = Json.asMap(Json.decode(Files.readString(Path.of("scenarios.json"))));
        var scenarios = Json.asMap(config.get("scenarios"));
        if (args.length != 1 || !scenarios.containsKey(args[0])) {
            throw new IllegalArgumentException("Choose a scenario: " + scenarios.keySet());
        }
        var sample = Json.asMap(scenarios.get(args[0]));
        var client = VedAstroClient.of(null);
        var result = Json.asMap(client.call((String) config.get("method"), Json.asMap(sample.get("parameters"))));
        var excerpt = new LinkedHashMap<String, Object>();
        for (var field : (List<?>) sample.get("show")) {
            if (result.containsKey(field)) {
                excerpt.put((String) field, result.get(field));
            }
        }
        System.out.println(Json.encode(excerpt));
    }
}
