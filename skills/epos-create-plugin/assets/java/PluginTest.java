import java.util.Arrays;

public class PluginTest {
    public static void main(String[] args) {
        byte[] input = {1, 2, 3};
        if (!Arrays.equals(input, Plugin.convert(input))) {
            throw new AssertionError("conversion mismatch");
        }
        try {
            Plugin.convert(new byte[0]);
            throw new AssertionError("empty input must fail");
        } catch (IllegalArgumentException expected) {
            // Expected.
        }
    }
}
