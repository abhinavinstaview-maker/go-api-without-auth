import io.restassured.RestAssured;
import io.restassured.response.Response;
import org.junit.jupiter.api.Test;
// For Test Execution Order
import org.junit.jupiter.api.TestMethodOrder;
import org.junit.jupiter.api.MethodOrderer;
import org.junit.jupiter.api.Order;

@TestMethodOrder(MethodOrderer.OrderAnnotation.class)

public class ApiTest {

    String baseUrl = "http://localhost:8080";

    static int createdUserId;

    @Test
    @Order(1)
    public void testHealthAPI() {

        Response response = RestAssured
                .given()
                .when()
                .get(baseUrl + "/health");

        System.out.println("API: GET /health");
        System.out.println("Status Code: " + response.getStatusCode());
        System.out.println("--------------------------");
    }

    @Test
    @Order(2)
    public void testGetUsers() {

        Response response = RestAssured
                .given()
                .when()
                .get(baseUrl + "/users");

        System.out.println("API: GET /users");
        System.out.println("Status Code: " + response.getStatusCode());
        System.out.println("--------------------------");
    }

    @Test
    @Order(3)
    public void testCreateUser() {

        // String body = "{ \"name\": \"Bob\" }";
        
        String name = "TestUser_" + System.currentTimeMillis();
        String body = "{ \"name\": \"" + name + "\" }";

        Response response = RestAssured
                .given()
                .header("Content-Type","application/json")
                .body(body)
                .when()
                .post(baseUrl + "/users");

        // Capture ID from response
        createdUserId = response.jsonPath().getInt("id");

        System.out.println("API: POST /users");
        System.out.println("Status Code: " + response.getStatusCode());
        System.out.println("--------------------------");
    }

    @Test
    @Order(4)
    public void testGetUserById() {

        Response response = RestAssured
                .given()
                .when()
                .get(baseUrl + "/users/" + createdUserId);

        System.out.println("API: GET /users/" + createdUserId);
        System.out.println("Status Code: " + response.getStatusCode());
        System.out.println("--------------------------");
    }

    @Test
    @Order(5)
    public void testDeleteUser() {

        Response response = RestAssured
                .given()
                .when()
                .delete(baseUrl + "/users/" + createdUserId);

        System.out.println("API: DELETE /users/" + createdUserId);
        System.out.println("Status Code: " + response.getStatusCode());
        System.out.println("--------------------------");
    }
}