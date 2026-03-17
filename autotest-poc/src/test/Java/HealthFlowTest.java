import io.restassured.RestAssured;
import io.restassured.response.Response;
import org.junit.jupiter.api.Test;

public class HealthFlowTest {

    String baseUrl = "http://localhost:8080";

    @Test
    public void testHealthAPI() {

        Response response = RestAssured
                .given()
                .when()
                .get(baseUrl + "/health");

        System.out.println("FLOW: Health Check");
        System.out.println("API: GET /health");
        System.out.println("Status Code: " + response.getStatusCode());
        System.out.println("--------------------------");
    }
}