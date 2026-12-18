import java.util.ArrayList;
import java.util.List;

public class ExampleRunner {

    static String createLabel(String orderId) {
        return "Label for " + orderId;
    }

    static String createLabel2(String orderId) {
        return "Label2 for " + orderId;
    }

    public static void main(String[] args) {
        
        List<String> example1 = new ArrayList<>();
        List<String> example2 = new ArrayList<>();

        for (int number = 1; number <= 10; number++) {
            String orderId = Integer.toString(number);
            example1.add(createLabel(orderId));
            example2.add(createLabel2(orderId));
        }

        System.out.println("\n");
        for (String label : example1) {
            System.out.println(label);
        }

        System.out.println("\n");
        for (String label : example2) {
            System.out.println(label);
        }
    }
}
