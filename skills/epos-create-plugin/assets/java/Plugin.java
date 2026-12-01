import java.io.IOException;

public class Plugin {
    // Identity example; replace with the requested conversion.
    static byte[] convert(byte[] input) {
        if (input.length == 0) {
            throw new IllegalArgumentException("input is empty");
        }
        return input;
    }

    public static void main(String[] args) throws IOException {
        try {
            byte[] output = convert(System.in.readAllBytes());
            System.out.write(output);
            System.out.flush();
        } catch (IllegalArgumentException e) {
            System.err.println(e.getMessage());
            System.exit(1);
        }
    }
}
