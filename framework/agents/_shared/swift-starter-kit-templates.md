# swift-starter-kit-templates — Templates Phase 3 (Isaac)

> Boilerplate Swift 6 pour le starter kit généré par isaac (27).
> Lire ce fichier au début de Phase 3 avant de générer les fichiers.
> Adapter chaque template aux endpoints de docs/api/ et aux choix de Phase 1-2.

---

## APIClient (actor, typed throws)

```swift
actor APIClient {
    static let shared = APIClient()
    private let baseURL: URL
    private let tokenManager: TokenManager
    private let session: URLSession

    init(baseURL: URL = URL(string: ProcessInfo.processInfo.environment["API_BASE_URL"]
        ?? "https://api.example.com")!) {
        self.baseURL = baseURL
        self.tokenManager = TokenManager.shared
        self.session = URLSession(configuration: .default)
    }

    func get<T: Decodable>(_ path: String) async throws(APIError) -> T {
        let request = try await buildRequest(method: "GET", path: path)
        return try await execute(request)
    }

    func post<T: Decodable, B: Encodable>(_ path: String, body: B) async throws(APIError) -> T {
        var request = try await buildRequest(method: "POST", path: path)
        request.httpBody = try JSONEncoder().encode(body)
        return try await execute(request)
    }

    private func buildRequest(method: String, path: String) async throws(APIError) -> URLRequest {
        var request = URLRequest(url: baseURL.appendingPathComponent(path))
        request.httpMethod = method
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        if let token = await tokenManager.accessToken {
            request.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        }
        request.setValue(UUID().uuidString, forHTTPHeaderField: "X-Request-ID")
        return request
    }

    private func execute<T: Decodable>(_ request: URLRequest) async throws(APIError) -> T {
        let (data, response) = try await session.data(for: request)
        guard let http = response as? HTTPURLResponse else { throw .networkError }
        guard (200..<300).contains(http.statusCode) else {
            throw .httpError(http.statusCode)
        }
        do {
            return try JSONDecoder().decode(T.self, from: data)
        } catch {
            throw .decodingError(error)
        }
    }
}
```

---

## AuthService (login, register, logout, SIWA)

```swift
actor AuthService {
    private let client: APIClient
    private let tokenManager: TokenManager

    func login(email: String, password: String) async throws(APIError) -> User {
        let response: AuthResponse = try await client.post("/api/v1/auth/login",
            body: LoginRequest(email: email, password: password))
        await tokenManager.store(accessToken: response.accessToken,
                                 refreshToken: response.refreshToken)
        return response.user
    }

    func register(email: String, password: String, name: String) async throws(APIError) -> User {
        let response: AuthResponse = try await client.post("/api/v1/auth/register",
            body: RegisterRequest(email: email, password: password, name: name))
        await tokenManager.store(accessToken: response.accessToken,
                                 refreshToken: response.refreshToken)
        return response.user
    }

    func logout() async throws(APIError) {
        try await client.post("/api/v1/auth/logout", body: EmptyBody())
        await tokenManager.clear()
    }

    // Sign in with Apple — si SIWA activé
    func signInWithApple(identityToken: String, authorizationCode: String) async throws(APIError) -> User {
        let response: AuthResponse = try await client.post("/api/v1/auth/apple",
            body: SIWARequest(identityToken: identityToken, authorizationCode: authorizationCode))
        await tokenManager.store(accessToken: response.accessToken,
                                 refreshToken: response.refreshToken)
        return response.user
    }
}
```

---

## PushService (APNs — si dans docs/api/)

```swift
import UserNotifications

actor PushService {
    private let client: APIClient

    func requestAuthorization() async throws -> Bool {
        let center = UNUserNotificationCenter.current()
        return try await center.requestAuthorization(options: [.alert, .badge, .sound])
    }

    // Appeler depuis AppDelegate.application(_:didRegisterForRemoteNotificationsWithDeviceToken:)
    func registerDevice(token: Data, bundleId: String) async throws {
        let tokenString = token.map { String(format: "%02x", $0) }.joined()
        let _: EmptyResponse = try await client.post("/api/v1/devices", body:
            DeviceRegistration(platform: "ios", pushToken: tokenString, bundleId: bundleId))
    }
}
```

---

## Swift Testing (Xcode 16, @Test/@Suite)

```swift
import Testing
@testable import Shared

@Suite("Auth Tests")
struct AuthTests {
    @Test("Login returns user on valid credentials")
    func testLoginSuccess() async throws {
        let mockClient = MockAPIClient()
        let service = AuthService(client: mockClient)
        let user = try await service.login(email: "test@test.com", password: "secret")
        #expect(user.email == "test@test.com")
    }

    @Test("Login throws on invalid credentials", arguments: ["", "short"])
    func testLoginInvalidPassword(password: String) async {
        let service = AuthService(client: MockAPIClient())
        await #expect(throws: APIError.self) {
            try await service.login(email: "test@test.com", password: password)
        }
    }
}
```

---

## LoginView (iOS)

```swift
struct LoginView: View {
    @State private var viewModel = AuthViewModel()
    @State private var email = ""
    @State private var password = ""

    var body: some View {
        NavigationStack {
            Form {
                Section("Connexion") {
                    TextField("Email", text: $email)
                        .textContentType(.emailAddress)
                        .keyboardType(.emailAddress)
                    SecureField("Mot de passe", text: $password)
                        .textContentType(.password)
                }

                if let error = viewModel.errorMessage {
                    Section { Text(error).foregroundStyle(.red) }
                }

                Button("Se connecter") {
                    Task { await viewModel.login(email: email, password: password) }
                }
                .disabled(viewModel.isLoading || email.isEmpty || password.isEmpty)
            }
            .navigationTitle("Connexion")
            .overlay { if viewModel.isLoading { ProgressView() } }
        }
    }
}
```

---

## Notes d'adaptation

- **APIClient** : adapter `baseURL` depuis `docs/api/openapi.yaml` (servers[0].url)
- **AuthService** : adapter les paths (`/api/v1/auth/login`) depuis `docs/api/authentication.md`
- **PushService** : inclure uniquement si `docs/api/push.md` existe
- **Swift Testing** : préféré (Xcode 16+) ; sinon XCTest si contrainte deployment target
- **LoginView** : adapter les champs selon le schéma auth de `docs/api/`
