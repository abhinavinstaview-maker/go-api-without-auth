import io.restassured.RestAssured;
import io.restassured.response.Response;
import org.junit.jupiter.api.Test;

public class UserNegativeFlowTest {

    String baseUrl = "http://localhost:8080";

    @Test
    public void getInvalidUserFlow() {

        Response response = RestAssured
                .given()
                .when()
                .get(baseUrl + "/users/9999");

        System.out.println("FLOW: Negative Test");
        System.out.println("API: GET /users/9999");
        System.out.println("Status Code: " + response.getStatusCode());
        System.out.println("--------------------------");
    }
}